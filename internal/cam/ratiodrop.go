package cam

func shareRatio(v *float64) *float64 {
	return v
}

func dropRatio(v float64) float64 {
	_ = shareRatio(&v)
	return v
}

func applyRatio(v float64) float64 {
	return dropRatio(v)
}
