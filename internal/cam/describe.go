package cam

import (
	"fmt"

	"cam-svaj/internal/kin"
)

func (s Spec) Describe() string {
	return fmt.Sprintf(
		"profile=%s h=%g mm beta=%g deg omega=%g rad/s grid=%d points",
		s.Profile.String(), s.Lift, s.BetaDeg, s.Omega, len(s.ThetaDeg),
	)
}

func (s Spec) DescribeLaw() string {
	return s.Profile.Describe()
}

func (s Spec) DisplayProfile() string {
	return s.Profile.DisplayName()
}

func (s Spec) EndpointSummary() string {
	ep := kin.EndpointProperties(s.Profile)
	out := ""
	if ep.StartVZero && ep.EndVZero {
		out += "两端 v=0"
	} else {
		out += "端点 v 非全零"
	}
	if ep.StartAZero && ep.EndAZero {
		out += "；两端 a=0"
	} else {
		out += "；端点 a≠0（固有特性）"
	}
	return out
}

func (s Spec) PeaksText() string {
	p := s.Peaks()
	return fmt.Sprintf(
		"v_max=%g mm/s, a_max=%g mm/s^2, j_max=%g mm/s^3",
		p.VMaxClosed, p.AMaxClosed, p.JMaxClosed,
	)
}

func (r Report) ContinuityText() string {
	return fmt.Sprintf(
		"s(0)=%g s(β)=%g v(β)=%g a(β)=%g ok=%v",
		r.Continuity.StartS, r.Continuity.LiftEndS,
		r.Continuity.LiftEndV, r.Continuity.LiftEndA,
		r.Continuity.OK,
	)
}
