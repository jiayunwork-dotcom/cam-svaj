package web

import (
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// staticHandler 从嵌入的 fs.FS 中取 web 子目录提供静态文件，
// 并暴露内置算例的 JSON 文件（/examples/<name>.json）。页面用
// 相对路径 fetch /examples/cycloid-30.json 即可加载内置算例。
//
// 入参 webFS 的顶层应含 web/ 目录（与 //go:embed web 一致）；
// 找不到路径时回退到 index.html，避免刷新子路径时 404。
func staticHandler(webFS fs.FS, examples map[string][]byte) http.Handler {
	if webFS == nil {
		return http.NotFoundHandler()
	}
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		return http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pathStr := r.URL.Path
		if strings.HasPrefix(pathStr, "/examples/") {
			serveExample(w, pathStr, examples)
			return
		}
		serveStatic(w, r, sub, pathStr)
	})
}

// serveStatic 在 web 子目录里按请求路径取文件；找不到时回退
// index.html。文件名一律经 path.Clean，杜绝目录穿越。
func serveStatic(w http.ResponseWriter, r *http.Request, sub fs.FS, requestPath string) {
	clean := path.Clean(strings.TrimPrefix(requestPath, "/"))
	if clean == "." || clean == "" {
		clean = "index.html"
	}
	if _, err := fs.Stat(sub, clean); err != nil {
		clean = "index.html"
	}
	f, err := sub.Open(clean)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	rs, ok := f.(io.ReadSeeker)
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), rs)
}

// serveExample 从内置算例表里找 <name>.json 文件返回。找不到时
// 返回 404 错误 JSON，而不是空响应。
func serveExample(w http.ResponseWriter, path string, examples map[string][]byte) {
	name := strings.TrimPrefix(path, "/examples/")
	name = strings.TrimSuffix(name, ".json")
	data, ok := examples[name]
	if !ok || name == "" {
		writeError(w, http.StatusNotFound, "example not found: "+name)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write(data)
}
