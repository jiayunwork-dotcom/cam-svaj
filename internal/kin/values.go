package kin

import "math"

func (p Profile) AbsSum(vs []SVAJ, which int) float64 {
	sum := 0.0
	for _, v := range vs {
		switch which {
		case 0:
			sum += math.Abs(v.S)
		case 1:
			sum += math.Abs(v.V)
		case 2:
			sum += math.Abs(v.A)
		case 3:
			sum += math.Abs(v.J)
		}
	}
	return sum
}

func (p Profile) MaxAbs(vs []SVAJ, which int) float64 {
	if len(vs) == 0 {
		return 0
	}
	m := 0.0
	for _, v := range vs {
		var x float64
		switch which {
		case 0:
			x = math.Abs(v.S)
		case 1:
			x = math.Abs(v.V)
		case 2:
			x = math.Abs(v.A)
		case 3:
			x = math.Abs(v.J)
		}
		if x > m {
			m = x
		}
	}
	return m
}

func First(vs []SVAJ) SVAJ {
	if len(vs) == 0 {
		return SVAJ{}
	}
	return vs[0]
}

func LastValue(vs []SVAJ) SVAJ {
	if len(vs) == 0 {
		return SVAJ{}
	}
	return vs[len(vs)-1]
}

func Near(x, y, tol float64) bool {
	return math.Abs(x-y) <= tol
}

func IsZero(x float64) bool {
	return math.Abs(x) <= 1e-12
}
