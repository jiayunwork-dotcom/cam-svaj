package kin

func Linspace(a, b float64, n int) []float64 {
	if n < 2 {
		return nil
	}
	out := make([]float64, n)
	step := (b - a) / float64(n-1)
	for i := 0; i < n; i++ {
		out[i] = a + step*float64(i)
	}
	out[n-1] = b
	return out
}

func UnitGrid(n int) []float64 {
	return Linspace(0, 1, n)
}

func Midpoint() float64 {
	return ParabolicSplitPoint
}

func Resolution(ts []float64) float64 {
	if len(ts) < 2 {
		return 0
	}
	return ts[1] - ts[0]
}

func Last(ts []float64) float64 {
	if len(ts) == 0 {
		return 0
	}
	return ts[len(ts)-1]
}
