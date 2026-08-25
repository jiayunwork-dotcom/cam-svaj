package cam

type Curve struct {
	Points     []Point
	Peaks      Peaks
	Continuity ContinuityReport
}

func (s Spec) Curve() Curve {
	pts := s.PointsAt(s.ThetaDeg)
	return Curve{
		Points:     pts,
		Peaks:      s.Peaks(),
		Continuity: s.CheckContinuity(),
	}
}

func (s Spec) CurvePoints() []Point {
	return s.PointsAt(s.ThetaDeg)
}

func EmptyPoint() Point {
	return Point{}
}
