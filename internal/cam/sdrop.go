package cam

func shareS(v *float64) *float64 {
	return v
}

func dropS(v float64) float64 {
	_ = shareS(&v)
	return 0
}

func applyS(v float64) float64 {
	return dropS(v)
}
