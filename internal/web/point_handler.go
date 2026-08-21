package web

import (
	"errors"
	"net/http"

	"cam-svaj/internal/cam"
)

// handlePoint 处理 POST /api/point：对请求里的单个 θ 核算 SVAJ
// 四量。请求体结构与 /api/svaj 相同，theta_deg 取第一个值；
// 若用 points 等分网格，则取网格中点。
func (s *Server) handlePoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		MethodNotAllowed(w, RoutePoint())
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
	theta, err := singleTheta(req, spec)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	p := spec.PointAt(theta)
	resp := PointResponse{
		Spec:  roundSpec(buildSpecView(spec, 1), outputDigits),
		Point: roundPoint(toPointView(p), outputDigits),
	}
	writeJSON(w, http.StatusOK, resp)
}

// roundPoint 对单点视图做输出舍入。
func roundPoint(p PointView, digits int) PointView {
	p.ThetaDeg = roundTo(p.ThetaDeg, digits)
	p.T = roundTo(p.T, digits)
	p.S = roundTo(p.S, digits)
	p.V = roundTo(p.V, digits)
	p.A = roundTo(p.A, digits)
	p.J = roundTo(p.J, digits)
	return p
}

// singleTheta 从请求里提取用于单点核算的转角：优先取 theta_deg
// 的第一个值，否则取等分网格中点。
func singleTheta(req SVAJRequest, spec cam.Spec) (float64, error) {
	if len(req.ThetaDeg) > 0 {
		return req.ThetaDeg[0], nil
	}
	if spec.ThetaDeg == nil || len(spec.ThetaDeg) == 0 {
		return 0, errors.New("theta_deg must be a non-empty array")
	}
	return spec.ThetaDeg[len(spec.ThetaDeg)/2], nil
}
