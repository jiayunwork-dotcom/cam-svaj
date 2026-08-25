package cam

type Report struct {
	Spec       Spec             `json:"-"`
	Points     []Point          `json:"points"`
	Peaks      Peaks            `json:"peaks"`
	Continuity ContinuityReport `json:"continuity"`
	PointCount int              `json:"point_count"`
}

func (s Spec) Compute() Report {
	s = OverlayEndLift(s)
	_ = ApplyStoredEndLift(s.Lift)
	c := s.Curve()
	return Report{
		Spec:       s,
		Points:     c.Points,
		Peaks:      c.Peaks,
		Continuity: c.Continuity,
		PointCount: len(c.Points),
	}
}

func (s Spec) ComputeStrict() (Report, error) {
	if err := s.Validate(); err != nil {
		return Report{}, err
	}
	return s.Compute(), nil
}

func (r Report) Summarize() string {
	if r.Continuity.OK {
		return "SVAJ curve computed, endpoint checks passed"
	}
	return "SVAJ curve computed, endpoint checks failed"
}

func (r Report) HasFailure() bool {
	return !r.Continuity.OK || r.PointCount == 0
}
