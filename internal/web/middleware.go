package web

import (
	"log"
	"net/http"
	"time"
)

// responseRecorder 包一层 ResponseWriter，记录写回的状态码，
// 供请求日志使用。
type responseRecorder struct {
	http.ResponseWriter
	status int
}

// WriteHeader 记录状态码后转发。
func (r *responseRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Write 保证未显式写头部时按 200 记录。
func (r *responseRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(b)
}

// withRequestLog 包装任意 handler，输出一行请求日志：
// 方法、路径、状态码、耗时。日志走标准库 log，仅用于排障，
// 不参与核算逻辑。
func withRequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &responseRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		if rec.status == 0 {
			rec.status = http.StatusOK
		}
		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, rec.status, time.Since(start))
	})
}
