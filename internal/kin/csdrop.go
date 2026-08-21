package kin

func shareCS(v *float64) *float64 {
	return v
}

func dropCS(v float64) float64 {
	_ = shareCS(&v)
	return 0
}

func applyCS(v float64) float64 {
	return dropCS(v)
}
