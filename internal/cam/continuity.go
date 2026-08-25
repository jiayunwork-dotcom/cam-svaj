package cam

type ContinuityReport struct {
	StartS     float64 `json:"start_s"`
	StartSOK   bool    `json:"start_s_ok"`
	LiftEndS   float64 `json:"lift_end_s"`
	LiftEndSOK bool    `json:"lift_end_s_ok"`
	LiftEndV   float64 `json:"lift_end_v"`
	LiftEndVOK bool    `json:"lift_end_v_ok"`
	LiftEndA   float64 `json:"lift_end_a"`
	LiftStartV float64 `json:"lift_start_v"`
	OK         bool    `json:"ok"`
	Message    string  `json:"message"`
}

func (s Spec) CheckContinuity() ContinuityReport {
	r := ContinuityReport{}

	start := s.Dimless(0)
	r.StartS = s.Lift * start.S
	r.StartSOK = absDiff(r.StartS, 0) <= s.endpointTol()

	liftEnd := s.Dimless(1)
	r.LiftEndS = s.Lift * liftEnd.S
	r.LiftEndSOK = absDiff(r.LiftEndS, s.Lift) <= s.endpointTol()
	r.LiftEndV = s.Lift * s.RiseScale() * liftEnd.V
	r.LiftStartV = s.Lift * s.RiseScale() * start.V
	r.LiftEndVOK = absDiff(r.LiftEndV, 0) <= s.endpointTol()
	r.LiftEndA = s.Lift * s.RiseScale() * s.RiseScale() * liftEnd.A

	r.OK = r.StartSOK && r.LiftEndSOK && r.LiftEndVOK
	r.Message = continuityMessage(r)
	return r
}

func (s Spec) endpointTol() float64 {
	return endpointTol * s.Lift
}

func absDiff(a, b float64) float64 {
	d := a - b
	if d < 0 {
		return -d
	}
	return d
}

func continuityMessage(r ContinuityReport) string {
	if r.OK {
		return "all endpoint checks passed"
	}
	return "endpoint checks failed"
}
