package kin

func CosineS(t float64) float64 {
	t = clampT(t)
	return (1 - cos(pi*t)) / 2
}

func CosineV(t float64) float64 {
	t = clampT(t)
	return pi / 2 * sin(pi*t)
}

func CosineA(t float64) float64 {
	t = clampT(t)
	return pi * pi / 2 * cos(pi*t)
}

func CosineJ(t float64) float64 {
	t = clampT(t)
	return -pi * pi * pi / 2 * sin(pi*t)
}

var CosinePeakSlope = pi / 2

var CosinePeakAccelCoeff = pi * pi / 2

func CosineEndpointAccel() float64 {
	return -pi * pi / 2
}
