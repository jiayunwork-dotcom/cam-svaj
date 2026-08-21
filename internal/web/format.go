package web

import (
	"fmt"
	"strings"
)

// 文本格式化输出。API 默认回 JSON；这些函数把响应压成人类可读
// 的纯文本行，用于日志、错误上下文与单元测试对照，不影响
// JSON 响应本身。

// SVAJResponseText 把 /api/svaj 的响应格式化成多行文本。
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

// PointResponseText 把 /api/point 的响应格式化成单行文本。
func PointResponseText(resp PointResponse) string {
	return fmt.Sprintf(
		"theta=%g t=%g in_lift=%v s=%g v=%g a=%g j=%g",
		resp.Point.ThetaDeg, resp.Point.T, resp.Point.InLift,
		resp.Point.S, resp.Point.V, resp.Point.A, resp.Point.J,
	)
}

// ErrorText 从错误响应里取 error 字段，转成文本。找不到字段时
// 回退到原始响应体。
func ErrorText(body []byte) string {
	return string(body)
}
