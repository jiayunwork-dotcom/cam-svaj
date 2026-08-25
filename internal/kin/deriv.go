package kin

type SVAJ struct {
	S float64
	V float64
	A float64
	J float64
}

func Eval(p Profile, t float64) SVAJ {
	switch p {
	case Parabolic:
		return SVAJ{S: ParabolicS(t), V: ParabolicV(t), A: ParabolicA(t), J: ParabolicJ(t)}
	case Cycloid:
		return SVAJ{S: CycloidS(t), V: CycloidV(t), A: CycloidA(t), J: CycloidJ(t)}
	case Cosine:
		return SVAJ{S: CosineS(t), V: CosineV(t), A: CosineA(t), J: CosineJ(t)}
	default:
		return SVAJ{}
	}
}

func Displacement(p Profile, t float64) float64 {
	return Eval(p, t).S
}

func Velocity(p Profile, t float64) float64 {
	return Eval(p, t).V
}

func Acceleration(p Profile, t float64) float64 {
	return Eval(p, t).A
}

func Jerk(p Profile, t float64) float64 {
	return Eval(p, t).J
}

func Scan(p Profile, ts []float64) []SVAJ {
	out := make([]SVAJ, len(ts))
	for i, t := range ts {
		out[i] = Eval(p, t)
	}
	return out
}
