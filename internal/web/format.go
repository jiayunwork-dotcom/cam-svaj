package web

import (
	"fmt"
	"strings"
)

func SVAJResponseText(resp SVAJResponse) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf(
		"spec: profile=%s lift=%g beta=%g omega=%g points=%d\n",
		resp.Spec.Profile, resp.Spec.Lift, resp.Spec.BetaDeg, resp.Spec.Omega, resp.PointCount,
	))
	b.WriteString(fmt.Sprintf(
		"peaks: v_max=%g (grid %g) a_max=%g (grid %g) j_max=%g (grid %g)\n",
		resp.Peaks.VMaxClosed, resp.Peaks.VMaxGrid,
		resp.Peaks.AMaxClosed, resp.Peaks.AMaxGrid,
		resp.Peaks.JMaxClosed, resp.Peaks.JMaxGrid,
	))
	b.WriteString(fmt.Sprintf(
		"continuity: s(0)=%g s(beta)=%g v(beta)=%g a(beta)=%g ok=%v\n",
		resp.Continuity.StartS, resp.Continuity.LiftEndS,
		resp.Continuity.LiftEndV, resp.Continuity.LiftEndA, resp.Continuity.OK,
	))
	b.WriteString(fmt.Sprintf("curve: %d points (first theta=%g, last theta=%g)\n",
		len(resp.Curve),
		func() float64 {
			if len(resp.Curve) == 0 {
				return 0
			}
			return resp.Curve[0].ThetaDeg
		}(),
		func() float64 {
			if len(resp.Curve) == 0 {
				return 0
			}
			return resp.Curve[len(resp.Curve)-1].ThetaDeg
		}(),
	))
	return b.String()
}

func PointResponseText(resp PointResponse) string {
	return fmt.Sprintf(
		"theta=%g t=%g in_lift=%v s=%g v=%g a=%g j=%g",
		resp.Point.ThetaDeg, resp.Point.T, resp.Point.InLift,
		resp.Point.S, resp.Point.V, resp.Point.A, resp.Point.J,
	)
}

func ErrorText(body []byte) string {
	return string(body)
}
