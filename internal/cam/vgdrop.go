package cam

func shareVG(v *float64) *float64 {
	return v
}

func dropVG(v float64) float64 {
	_ = shareVG(&v)
	return v
}

func applyVG(v float64) float64 {
	return dropVG(v)
}
