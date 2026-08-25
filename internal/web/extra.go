package web

import (
	"net/http"

	"cam-svaj/internal/cam"
)

type scalingResponse struct {
	Profile       string  `json:"profile"`
	Lift          float64 `json:"lift"`
	DoubledLift   float64 `json:"doubled_lift"`
	VelocityRatio float64 `json:"velocity_ratio"`
	AccelRatio    float64 `json:"accel_ratio"`
	JerkRatio     float64 `json:"jerk_ratio"`
	LinearRatio   float64 `json:"linear_ratio"`
}

type endpointsResponse struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Doc    string `json:"doc"`
}

type infoResponse struct {
	Name     string   `json:"name"`
	Version  string   `json:"version"`
	Profiles []string `json:"profiles"`
	Routes   []string `json:"routes"`
}

type fieldView struct {
	Key  string `json:"key"`
	Desc string `json:"desc"`
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "/api/health")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "/api/version")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": "cam-svaj", "version": "1.0.0"})
}

func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "/api/info")
		return
	}
	writeJSON(w, http.StatusOK, infoResponse{
		Name:     "cam-svaj",
		Version:  "1.0.0",
		Profiles: AllProfiles(),
		Routes:   APIRoutes,
	})
}

func (s *Server) handleEndpoints(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "/api/endpoints")
		return
	}
	writeJSON(w, http.StatusOK, []endpointsResponse{
		{Method: "POST", Path: "/api/svaj", Doc: "全转角网格 SVAJ 核算"},
		{Method: "POST", Path: "/api/point", Doc: "单点 SVAJ 核算"},
		{Method: "POST", Path: "/api/peaks", Doc: "闭式与网格峰值对照"},
		{Method: "POST", Path: "/api/continuity", Doc: "端点连续性检查"},
		{Method: "POST", Path: "/api/scaling", Doc: "升程加倍比例核验"},
		{Method: "GET", Path: "/api/health", Doc: "健康检查"},
		{Method: "GET", Path: "/api/info", Doc: "服务信息"},
		{Method: "GET", Path: "/api/endpoints", Doc: "路由列表"},
	})
}

func (s *Server) handleProfiles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "/api/profiles")
		return
	}
	writeJSON(w, http.StatusOK, AllProfiles())
}

func (s *Server) handleFields(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "/api/fields")
		return
	}
	rows := make([]fieldView, 0, len(RequestFields))
	for _, f := range RequestFields {
		rows = append(rows, fieldView{Key: f.Key, Desc: f.Desc})
	}
	writeJSON(w, http.StatusOK, rows)
}

func (s *Server) handleCurve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		MethodNotAllowed(w, "/api/curve")
		return
	}
	req, err := decodeRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	spec, err := buildSpec(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	rep := spec.Compute()
	curve := make([]PointView, 0, len(rep.Points))
	for _, p := range rep.Points {
		curve = append(curve, toPointView(p))
	}
	writeJSON(w, http.StatusOK, roundCurve(curve, outputDigits))
}

func (s *Server) handlePeaks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		MethodNotAllowed(w, "/api/peaks")
		return
	}
	req, err := decodeRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	spec, err := buildSpec(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, roundPeaks(toPeaksView(spec.Peaks()), outputDigits))
}

func (s *Server) handleContinuity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		MethodNotAllowed(w, "/api/continuity")
		return
	}
	req, err := decodeRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	spec, err := buildSpec(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toContinuityView(spec.CheckContinuity()))
}

func (s *Server) handleScaling(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		MethodNotAllowed(w, "/api/scaling")
		return
	}
	req, err := decodeRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	spec, err := buildSpec(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	doubled := spec.ScaleLiftSpec(2)
	basePeaks := spec.Peaks()
	doubledPeaks := doubled.Peaks()
	basePts := spec.CurvePoints()
	doubledPts := doubled.CurvePoints()
	ratio := cam.LinearScaleRatio(
		cam.DoubleLiftRatio(basePts, doubledPts, func(p cam.Point) float64 { return p.S }),
		2,
	)
	writeJSON(w, http.StatusOK, scalingResponse{
		Profile:       spec.Profile.String(),
		Lift:          spec.Lift,
		DoubledLift:   doubled.Lift,
		VelocityRatio: doubledPeaks.VMaxClosed / basePeaks.VMaxClosed,
		AccelRatio:    doubledPeaks.AMaxClosed / basePeaks.AMaxClosed,
		JerkRatio:     doubledPeaks.JMaxClosed / basePeaks.JMaxClosed,
		LinearRatio:   ratio,
	})
}
