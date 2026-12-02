package types

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var (
	Version     = "v1.0.5"
	GitHubOwner = "Shireney"
	GitHubRepo  = "path-split"
)

// ReleaseInfo 版本信息
type ReleaseInfo struct {
	HasRelease     bool   `json:"hasRelease"`
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	DownloadURL    string `json:"downloadURL"`
	ReleaseNotes   string `json:"releaseNotes"`
}

type githubRelease struct {
	TagName string `json:"tag_name"`
	Body    string `json:"body"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

type DownloadResult struct {
	FileName string `json:"fileName"`
	FilePath string `json:"filePath"`
}

type DownloadProgress struct {
	Stage   string `json:"stage"`
	Percent int    `json:"percent"`
	Message string `json:"message"`
}

type ProgressFunc func(p DownloadProgress)

// CheckRelease 检查版本
func CheckRelease() (ReleaseInfo, error) {
	releaseInfo := ReleaseInfo{CurrentVersion: strings.TrimPrefix(Version, "v")}
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", GitHubOwner, GitHubRepo)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return releaseInfo, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "path-split")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return releaseInfo, err
	}
	defer resp.Body.Close()
	all, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return releaseInfo, err
	}
	if resp.StatusCode != http.StatusOK {
		return releaseInfo, fmt.Errorf("github api %d: %s", resp.StatusCode, strings.TrimSpace(string(all)))
	}
	var release githubRelease
	if err := json.Unmarshal(all, &release); err != nil {
		return releaseInfo, err
	}
	latest := strings.TrimPrefix(release.TagName, "v")
	releaseInfo.LatestVersion = latest
	releaseInfo.ReleaseNotes = strings.TrimSpace(release.Body)
	releaseInfo.HasRelease = compareVersion(releaseInfo.CurrentVersion, releaseInfo.LatestVersion) > 0
	// 自动更新用便携 exe（无需 UAC）；不要用 setup（machine 安装包会要求提权导致静默失败）
	for _, asset := range release.Assets {
		name := strings.ToLower(asset.Name)
		if strings.HasSuffix(name, ".exe") && strings.Contains(name, "windows-amd64") && !strings.Contains(name, "setup") {
			releaseInfo.DownloadURL = asset.BrowserDownloadURL
			break
		}
	}
	return releaseInfo, nil
}

func DownloadRelease(url string, onProgress ProgressFunc) (DownloadResult, error) {
	result := DownloadResult{}
	if strings.TrimSpace(url) == "" {
		return result, errors.New("下载地址为空")
	}
	emit := func(percent int, msg string) {
		if onProgress != nil {
			if percent < 0 {
				percent = 0
			}
			if percent > 100 {
				percent = 100
			}
			onProgress(DownloadProgress{Stage: "download", Percent: percent, Message: msg})
		}
	}
	emit(0, "开始下载")
	dir := filepath.Join(os.TempDir(), "path-split-release")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return result, err
	}
	name := filepath.Base(strings.Split(url, "?")[0])
	if name == "" || name == "." || name == "/" {
		name = "path-split-setup.exe"
	}
	dest := filepath.Join(dir, name)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return result, err
	}
	req.Header.Set("User-Agent", "path-split")
	client := &http.Client{Timeout: 15 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("download failed: %d", resp.StatusCode)
	}
	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return result, err
	}
	total := resp.ContentLength
	var written int64
	buf := make([]byte, 32*1024)
	lastPct := -1
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				_ = f.Close()
				_ = os.Remove(tmp)
				return result, werr
			}
			written += int64(n)
			if total > 0 {
				pct := int(written * 100 / total)
				if pct != lastPct {
					lastPct = pct
					emit(pct, "正在下载")
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			_ = f.Close()
			_ = os.Remove(tmp)
			return result, readErr
		}
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return result, err
	}
	_ = os.Remove(dest)
	if err := os.Rename(tmp, dest); err != nil {
		return result, err
	}
	emit(100, "下载完成")
	result.FileName = name
	result.FilePath = dest
	return result, nil
}

// ApplyRelease 拉起自身子进程做更新（不用 bat/ps1，避免无日志、不重启）
// 子进程参数：--apply-update <setupPath> <parentPid> <installDir>
func ApplyRelease(setupPath string) error {
	setupPath = strings.TrimSpace(setupPath)
	if setupPath == "" {
		return errors.New("安装路径为空")
	}
	if _, err := os.Stat(setupPath); err != nil {
		return fmt.Errorf("安装包不存在: %w", err)
	}
	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exePath, err = filepath.Abs(exePath)
	if err != nil {
		return err
	}
	cmd := exec.Command(
		exePath,
		"--apply-update",
		setupPath,
		strconv.Itoa(os.Getpid()),
		filepath.Dir(exePath),
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
		// CREATE_NO_WINDOW | CREATE_NEW_PROCESS_GROUP | CREATE_BREAKAWAY_FROM_JOB
		CreationFlags: 0x08000000 | 0x00000200 | 0x01000000,
	}
	return cmd.Start()
}

// RunApplyUpdate 由 main 在 --apply-update 时调用（独立进程，主程序退出后继续）
func RunApplyUpdate(setupPath, parentPidStr, installDir string) {
	logPath := filepath.Join(os.TempDir(), "path-split-update.log")
	logf := func(format string, args ...any) {
		f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return
		}
		defer f.Close()
		_, _ = fmt.Fprintf(f, time.Now().Format("15:04:05")+" "+format+"\n", args...)
	}

	logf("updater start setup=%s pid=%s dir=%s", setupPath, parentPidStr, installDir)
	parentPid, _ := strconv.Atoi(parentPidStr)
	for i := 0; i < 90; i++ {
		if parentPid > 0 && !pidAlive(parentPid) {
			break
		}
		time.Sleep(time.Second)
	}
	logf("parent exited")
	time.Sleep(time.Second)

	exe := filepath.Join(installDir, "path-split.exe")
	bak := exe + ".old"

	// 便携包：直接覆盖原目录 exe（不走 NSIS，避免 elevation）
	if strings.Contains(strings.ToLower(filepath.Base(setupPath)), "setup") {
		logf("running setup /S /D=%s", installDir)
		cmd := exec.Command(setupPath, "/S", "/D="+installDir)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		out, err := cmd.CombinedOutput()
		logf("setup err=%v out=%s", err, strings.TrimSpace(string(out)))
		if err != nil {
			logf("setup failed, abort restart")
			return
		}
	} else {
		logf("replace exe: %s -> %s", setupPath, exe)
		_ = os.Remove(bak)
		if err := os.Rename(exe, bak); err != nil {
			logf("rename old exe failed: %v", err)
			return
		}
		if err := copyFile(setupPath, exe); err != nil {
			logf("copy new exe failed: %v", err)
			_ = os.Rename(bak, exe) // 回滚
			return
		}
		_ = os.Remove(bak)
		logf("replace ok")
	}

	if _, err := os.Stat(exe); err != nil {
		logf("exe missing: %v", err)
		return
	}
	start := exec.Command(exe)
	start.Dir = installDir
	if err := start.Start(); err != nil {
		logf("restart failed: %v", err)
		return
	}
	logf("restarted ok")
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

func pidAlive(pid int) bool {
	cmd := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/NH")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	b, err := cmd.Output()
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, strconv.Itoa(pid)) && !strings.Contains(strings.ToLower(s), "no tasks")
}

func compareVersion(current, latest string) int {
	currents, latests := versionParts(current), versionParts(latest)
	c := len(currents)
	if len(latests) > c {
		c = len(latests)
	}
	for i := 0; i < c; i++ {
		var ci, li int
		if i < len(currents) {
			ci = currents[i]
		}
		if i < len(latests) {
			li = latests[i]
		}
		if ci > li {
			return -1
		}
		if ci < li {
			return 1
		}
	}
	return 0
}

func versionParts(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.Index(v, "-+"); i >= 0 {
		v = v[:i]
	}
	segs := strings.Split(v, ".")
	out := make([]int, 0, len(segs))
	for _, seg := range segs {
		atoi, err := strconv.Atoi(seg)
		if err != nil {
			continue
		}
		out = append(out, atoi)
	}
	return out
}
