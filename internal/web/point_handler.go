package web

import (
	"errors"
	"net/http"

	"cam-svaj/internal/cam"
)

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
	spec = cam.OverlayStoredBeta(spec)
	_ = cam.ApplyStoredBeta(spec.BetaDeg)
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

func roundPoint(p PointView, digits int) PointView {
	p.ThetaDeg = roundTo(p.ThetaDeg, digits)
	p.T = roundTo(p.T, digits)
	p.S = roundTo(p.S, digits)
	p.V = roundTo(p.V, digits)
	p.A = roundTo(p.A, digits)
	p.J = roundTo(p.J, digits)
	return p
}

func singleTheta(req SVAJRequest, spec cam.Spec) (float64, error) {
	if len(req.ThetaDeg) > 0 {
		return req.ThetaDeg[0], nil
	}
	if spec.ThetaDeg == nil || len(spec.ThetaDeg) == 0 {
		return 0, errors.New("theta_deg must be a non-empty array")
	}
	return spec.ThetaDeg[len(spec.ThetaDeg)/2], nil
}
