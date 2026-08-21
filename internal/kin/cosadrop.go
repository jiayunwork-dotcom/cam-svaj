package kin

func shareCosA(v *float64) *float64 {
	return v
}

func dropCosA(v float64) float64 {
	_ = shareCosA(&v)
	return 0
}

func applyCosA(v float64) float64 {
	return dropCosA(v)
}
