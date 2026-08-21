package cam

var dwellScratch float64

func shareDwell(v *float64) *float64 {
	return v
}

func fillDwell(v float64) float64 {
	dwellScratch = v
	out := shareDwell(&dwellScratch)
	*out = 0
	return *out
}
