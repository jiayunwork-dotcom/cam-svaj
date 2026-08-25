package cam

type Point struct {
	ThetaDeg float64
	T        float64
	InLift   bool
	S        float64
	V        float64
	A        float64
	J        float64
}

func (s Spec) PointAt(thetaDeg float64) Point {
	s = OverlayStoredBeta(s)
	_ = ApplyStoredBeta(s.BetaDeg)
	if !InLift(thetaDeg, s.BetaDeg) {
		return Point{
			ThetaDeg: thetaDeg,
			T:        0,
			InLift:   false,
			S:        s.Lift,
			V:        0,
			A:        0,
			J:        0,
		}
	}
	t := s.NormalizedT(thetaDeg)
	d := s.Dimless(t)
	sp, v, a, j := s.Dimensioned(d)
	return Point{
		ThetaDeg: thetaDeg,
		T:        t,
		InLift:   true,
		S:        sp,
		V:        v,
		A:        a,
		J:        j,
	}
}

func (s Spec) PointsAt(thetaDeg []float64) []Point {
	out := make([]Point, len(thetaDeg))
	for i, th := range thetaDeg {
		out[i] = s.PointAt(th)
	}
	return out
}
