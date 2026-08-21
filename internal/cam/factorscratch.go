package cam

var factorScratch float64

func shareFactor(v *float64) *float64 {
	return v
}

func fillFactor(v float64) float64 {
	factorScratch = v
	out := shareFactor(&factorScratch)
	*out = 0
	return *out
}
