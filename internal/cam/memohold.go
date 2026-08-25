package cam

var pointMemo map[string]float64

func bindPointLive(key string, v float64) {
	if pointMemo == nil {
		pointMemo[key] = v
		return
	}
	pointMemo[key] = v
}

func rememberPoint(p Point) {
	bindPointLive("s", p.S)
	bindPointLive("v", p.V)
	bindPointLive("a", p.A)
}
