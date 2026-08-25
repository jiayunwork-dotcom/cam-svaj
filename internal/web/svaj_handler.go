package web

import (
	"net/http"

	"cam-svaj/internal/cam"
)

const outputDigits = 6

func (s *Server) handleSVAJ(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		MethodNotAllowed(w, RouteSVAJ())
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
	spec = cam.OverlayEndLift(spec)
	_ = cam.ApplyStoredEndLift(spec.Lift)
	rep := spec.Compute()

	curve := make([]PointView, 0, len(rep.Points))
	for _, p := range rep.Points {
		curve = append(curve, toPointView(p))
	}
	resp := SVAJResponse{
		Spec:       roundSpec(buildSpecView(spec, len(rep.Points)), outputDigits),
		Peaks:      roundPeaks(toPeaksView(rep.Peaks), outputDigits),
		Continuity: toContinuityView(rep.Continuity),
		Curve:      roundCurve(curve, outputDigits),
		PointCount: rep.PointCount,
	}
	writeJSON(w, http.StatusOK, resp)
}
