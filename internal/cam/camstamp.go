package cam

func stampCam(idx map[string]float64, k string, v float64) {
	idx[k] = v
}

func bindCam() {
	var idx map[string]float64
	stampCam(idx, "cam", 1)
}
