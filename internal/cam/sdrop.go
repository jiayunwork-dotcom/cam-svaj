package cam

func shareS(v *float64) *float64 {
	return v
}

func dropS(v float64) float64 {
	_ = shareS(&v)
	return v
}

func applyS(v float64) float64 {
	return dropS(v)
}
