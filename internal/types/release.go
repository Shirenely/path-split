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
	Version     = "v1.0.4"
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
	for _, asset := range release.Assets {
		name := strings.ToLower(asset.Name)
		if strings.Contains(name, "setup") && strings.Contains(name, ".exe") {
			releaseInfo.DownloadURL = asset.BrowserDownloadURL
			break
		}
	}
	return releaseInfo, nil
}

func DownloadRelease(url string) (DownloadResult, error) {
	result := DownloadResult{}
	if strings.TrimSpace(url) == "" {
		return result, errors.New("下载地址为空")
	}
	dir := filepath.Join(os.TempDir(), "path-split-release")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return result, err
	}
	name := filepath.Base(strings.Split(url, "?")[0])
	if name == "" || name == "." || name == "/" {
		name = "path-split-release.exe"
	}
	dest := filepath.Join(dir, name)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return result, err
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")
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
	_, copyErr := io.Copy(f, resp.Body)
	closeErr := f.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(tmp)
		return result, errors.New("下载文件时出错")
	}
	_ = os.Remove(dest)
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(dest)
		return result, err
	}
	result.FileName = name
	result.FilePath = dest
	return result, nil
}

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
	exeName := filepath.Base(exePath)
	installDir := filepath.Dir(exePath) // 原安装目录，例如 D:\path-split
	quote := func(s string) string {
		return strings.ReplaceAll(s, "'", "''")
	}
	// /S 静默；/D=原目录（必须最后，且不要额外引号）
	ps := fmt.Sprintf(
		`$ErrorActionPreference='SilentlyContinue';`+
			`$proc='%s' -replace '\.exe$','';`+
			`$setup='%s'; $exe='%s'; $dir='%s';`+
			`for($i=0;$i -lt 60;$i++){ if(-not (Get-Process -Name $proc -EA SilentlyContinue)){break}; Start-Sleep -Seconds 1 };`+
			`Stop-Process -Name $proc -Force -EA SilentlyContinue;`+
			`Start-Sleep -Seconds 1;`+
			`Start-Process -FilePath $setup -ArgumentList @('/S', "/D=$dir") -Wait;`+
			`if(Test-Path -LiteralPath $exe){ Start-Process -FilePath $exe }`,
		quote(exeName), quote(setupPath), quote(exePath), quote(installDir),
	)
	cmd := exec.Command(
		"powershell.exe",
		"-NoProfile",
		"-ExecutionPolicy", "Bypass",
		"-WindowStyle", "Hidden",
		"-Command", ps,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x00000008 | 0x08000000,
	}
	return cmd.Start()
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
