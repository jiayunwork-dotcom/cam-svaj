package kin

func ParabolicS(t float64) float64 {
	t = clampT(t)
	if t < 0.5 {
		return 2 * t * t
	}
	d := 1 - t
	return 1 - 2*d*d
}

func ParabolicV(t float64) float64 {
	t = clampT(t)
	if t < 0.5 {
		return 4 * t
	}
	return 4 * (1 - t)
}

func ParabolicA(t float64) float64 {
	t = clampT(t)
	if t < 0.5 {
		return 4
	}
	return -4
}

func ParabolicJ(t float64) float64 {
	return 0
}

const ParabolicSplitPoint = 0.5

func InParabolicRiseHalf(t float64) bool {
	return clampT(t) < ParabolicSplitPoint
}
