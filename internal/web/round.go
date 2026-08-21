package web

import "math"

// 数值输出精度。API 响应里的浮点量统一舍入到 6 位小数，
// 避免把 1e-16 级别的浮点尾巴展示给用户；内部计算仍是全精度。

// roundTo 把 x 舍入到小数点后 digits 位。
func roundTo(x float64, digits int) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	pow := math.Pow10(digits)
	return math.Round(x*pow) / pow
}

// roundCurve 对整条点列做输出舍入，返回新的切片（不修改入参）。
func roundCurve(in []PointView, digits int) []PointView {
	out := make([]PointView, len(in))
	for i, p := range in {
		out[i] = PointView{
			ThetaDeg: roundTo(p.ThetaDeg, digits),
			T:        roundTo(p.T, digits),
			InLift:   p.InLift,
			S:        roundTo(p.S, digits),
			V:        roundTo(p.V, digits),
			A:        roundTo(p.A, digits),
			J:        roundTo(p.J, digits),
		}
	}
	return out
}

// roundPeaks 对峰值视图做输出舍入。
func roundPeaks(p PeaksView, digits int) PeaksView {
	p.VMaxClosed = roundTo(p.VMaxClosed, digits)
	p.VMaxGrid = roundTo(p.VMaxGrid, digits)
	p.AMaxClosed = roundTo(p.AMaxClosed, digits)
	p.AMaxGrid = roundTo(p.AMaxGrid, digits)
	p.JMaxClosed = roundTo(p.JMaxClosed, digits)
	p.JMaxGrid = roundTo(p.JMaxGrid, digits)
	p.PeakVelocityAt = roundTo(p.PeakVelocityAt, digits)
	p.PeakAccelAt = roundTo(p.PeakAccelAt, digits)
	return p
}

// roundSpec 对参数回显做输出舍入。
func roundSpec(s SpecView, digits int) SpecView {
	s.Lift = roundTo(s.Lift, digits)
	s.BetaDeg = roundTo(s.BetaDeg, digits)
	s.Omega = roundTo(s.Omega, digits)
	return s
}
