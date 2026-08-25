package cam

import "math"

func Double(x float64) float64 {
	return 2 * x
}

func Half(x float64) float64 {
	return 0.5 * x
}

func (s Spec) ScaleLiftSpec(factor float64) Spec {
	out := s
	out.Lift = s.Lift * factor
	return out
}

func (s Spec) ScaleBetaSpec(factor float64) Spec {
	out := s
	out.BetaDeg = s.BetaDeg * factor
	return out
}

func LinearScaleRatio(y, x float64) float64 {
	return y / x
}

func DoubleLiftRatio(base, doubled []Point, quantity func(Point) float64) float64 {
	if len(base) == 0 || len(doubled) != len(base) {
		return math.NaN()
	}
	var sumB, sumD float64
	for i := range base {
		sumB += quantity(base[i])
		sumD += quantity(doubled[i])
	}
	if sumB == 0 {
		return math.NaN()
	}
	return sumD / sumB
}

func PeakVelocityRatio(a, b Spec) float64 {
	va := a.Peaks().VMaxClosed
	vb := b.Peaks().VMaxClosed
	if vb == 0 {
		return math.NaN()
	}
	return va / vb
}

func (s Spec) HalfSpeedTheta() float64 {
	return s.BetaDeg / 2
}
