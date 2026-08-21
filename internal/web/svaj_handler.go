package web

import (
	"net/http"
)

// 响应数值统一舍入到 6 位小数输出。
const outputDigits = 6

// handleSVAJ 处理 POST /api/svaj：对整条 θ 网格做 SVAJ 核算，
// 返回点列、峰值与端点连续性检查。任何校验失败都以 error JSON
// 返回，状态码 400。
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
