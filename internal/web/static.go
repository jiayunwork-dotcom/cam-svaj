package web

import (
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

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
