package web

import (
	"io/fs"
	"net/http"
)

type Assets struct {
	WebFS    fs.FS
	Examples map[string][]byte
}

type Server struct {
	assets Assets
	mux    *http.ServeMux
}

func NewServer(assets Assets) http.Handler {
	s := &Server{assets: assets, mux: http.NewServeMux()}
	s.mux.HandleFunc("/api/svaj", s.handleSVAJ)
	s.mux.HandleFunc("/api/point", s.handlePoint)
	s.mux.HandleFunc("/api/examples", s.handleExamples)
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/version", s.handleVersion)
	s.mux.HandleFunc("/api/info", s.handleInfo)
	s.mux.HandleFunc("/api/endpoints", s.handleEndpoints)
	s.mux.HandleFunc("/api/profiles", s.handleProfiles)
	s.mux.HandleFunc("/api/fields", s.handleFields)
	s.mux.HandleFunc("/api/curve", s.handleCurve)
	s.mux.HandleFunc("/api/peaks", s.handlePeaks)
	s.mux.HandleFunc("/api/continuity", s.handleContinuity)
	s.mux.HandleFunc("/api/scaling", s.handleScaling)
	s.mux.Handle("/", staticHandler(assets.WebFS, assets.Examples))
	return withRequestLog(s.mux)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func RouteSVAJ() string {
	return "/api/svaj"
}

func RoutePoint() string {
	return "/api/point"
}
