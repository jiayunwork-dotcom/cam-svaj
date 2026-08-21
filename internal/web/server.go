// Package web 提供 cam-svaj 的 HTTP 控制台。
//
// 路由：
//
//	POST /api/svaj   整条转角网格的 SVAJ 点列 + 峰值 + 端点检查
//	POST /api/point  单个转角的 SVAJ 四量
//	GET  /           托管 web/ 静态页面（前端三件套）
//
// 错误一律以 {"error": "..."} JSON 返回，页面与 curl 都能读到
// 后端失败原因，不做静默错值。静态页面由 Go 同进程托管，页面
// 上的所有数字都来自上面两个 API，前端不写死任何曲线。
package web

import (
	"io/fs"
	"net/http"
)

// Assets 是构造服务所需的静态资源与内置算例。
type Assets struct {
	WebFS    fs.FS            // web/ 静态目录
	Examples map[string][]byte // 内置算例，键为算例名（如 "cycloid-30"）
}

// Server 持有路由 mux 与静态资源。
type Server struct {
	assets Assets
	mux    *http.ServeMux
}

// NewServer 注册全部路由并返回可用的 http.Handler。
func NewServer(assets Assets) http.Handler {
	s := &Server{assets: assets, mux: http.NewServeMux()}
	s.mux.HandleFunc("/api/svaj", s.handleSVAJ)
	s.mux.HandleFunc("/api/point", s.handlePoint)
	s.mux.HandleFunc("/api/examples", s.handleExamples)
	s.mux.Handle("/", staticHandler(assets.WebFS, assets.Examples))
	return withRequestLog(s.mux)
}

// ServeHTTP 转发到内部 mux。
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// RouteSVAJ 返回 /api/svaj 的注册路径，供测试与文档引用，
// 保证提问里出现的路径字面量与实现一致。
func RouteSVAJ() string {
	return "/api/svaj"
}

// RoutePoint 返回 /api/point 的注册路径。
func RoutePoint() string {
	return "/api/point"
}
