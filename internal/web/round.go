package web

import "math"

func roundTo(x float64, digits int) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	pow := math.Pow10(digits)
	return math.Round(x*pow) / pow
}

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

func roundSpec(s SpecView, digits int) SpecView {
	s.Lift = roundTo(s.Lift, digits)
	s.BetaDeg = roundTo(s.BetaDeg, digits)
	s.Omega = roundTo(s.Omega, digits)
	return s
}
