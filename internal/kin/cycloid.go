package kin

func CycloidS(t float64) float64 {
	t = clampT(t)
	return t - sin(2*pi*t)/(2*pi)
}

func CycloidV(t float64) float64 {
	t = clampT(t)
	return 1 - cos(2*pi*t)
}

func CycloidA(t float64) float64 {
	t = clampT(t)
	return 2 * pi * sin(2*pi*t)
}

func CycloidJ(t float64) float64 {
	t = clampT(t)
	return 4 * pi * pi * cos(2*pi*t)
}

const CycloidPeakSlope = 2.0

var CycloidPeakAccelCoeff = 2 * pi

var CycloidPeakJerkCoeff = 4 * pi * pi

func CycloidZeroAccelT() []float64 {
	return []float64{0, 1}
}
