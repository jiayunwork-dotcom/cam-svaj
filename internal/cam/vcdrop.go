package cam

func shareVC(v *float64) *float64 {
	return v
}

func dropVC(v float64) float64 {
	_ = shareVC(&v)
	return 0
}

func applyVC(v float64) float64 {
	return dropVC(v)
}
