package types

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type route struct {
	prefix string
	handle http.Handler
}

type routes []route

func buildRouters(items []route) routes {
	rs := make(routes, len(items))
	copy(rs, items)
	for i := range items {
		rs[i].prefix = normalizePrefix(items[i].prefix)
	}
	sort.SliceStable(rs, func(i, j int) bool {
		return len(rs[i].prefix) > len(rs[j].prefix)
	})
	return rs
}

func normalizePrefix(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return "/"
	}
	if !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}
	if prefix != "/" {
		prefix = strings.TrimRight(prefix, "/")
	}
	return prefix
}

func (rs routes) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	for _, rt := range rs {
		if rt.prefix == "/" || path == rt.prefix || strings.HasPrefix(path, rt.prefix+"/") {
			rt.handle.ServeHTTP(w, r)
			return
		}
	}
	http.NotFound(w, r)
}

func newPortPrefix(port int, prefix string) http.Handler {
	target, _ := url.Parse(LOCAL_HOST + ":" + strconv.Itoa(port))
	proxy := httputil.NewSingleHostReverseProxy(target)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, prefix)
		if path == "" {
			path = "/"
		}
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		r.URL.Path = path
		r.Host = net.JoinHostPort(LOCAL_HOST_NOT_PREFIX, strconv.Itoa(port))
		proxy.ServeHTTP(w, r)
	})
}

func newLocalStatic(prefix, absDir string) (http.Handler, error) {
	if !filepath.IsAbs(absDir) && !(len(absDir) > 1 && absDir[0] == '\\' && absDir[1] == '\\') {
		return nil, fmt.Errorf("静态目录必须是绝对路径: %s", absDir)

	}
	info, err := os.Stat(absDir)
	if err != nil {
		return nil, fmt.Errorf("无法访问静态目录: %s", absDir)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("静态目录不存在: %s", absDir)
	}
	fs := http.FileServer(http.Dir(absDir))
	if prefix == "/" {
		return fs, nil
	}
	return http.StripPrefix(prefix, fs), nil

}

func buildFromConfig(data ConfigData) (routes, error) {
	items := make([]route, 0, len(data.Configs))
	for _, c := range data.Configs {
		prefix := normalizePrefix(c.Prefix)
		hasPort := c.Port > 0
		hasTarget := strings.TrimSpace(c.Target) != ""
		switch {
		case hasPort && hasTarget:
			return nil, fmt.Errorf("前缀 %s: port 与 target 不能同时填", prefix)
		case hasPort:
			items = append(items, route{prefix: prefix, handle: newPortPrefix(c.Port, prefix)})
		case hasTarget:
			h, err := newLocalStatic(prefix, c.Target)
			if err != nil {
				return nil, err
			}
			items = append(items, route{prefix: prefix, handle: h})
		default:
			return nil, fmt.Errorf("前缀 %s: port 与 target 至少填一个", prefix)
		}
	}
	return buildRouters(items), nil
}
