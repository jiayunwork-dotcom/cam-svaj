package cam

import (
	"math"

	"cam-svaj/internal/kin"
)

type Peaks struct {
	Profile        kin.Profile `json:"profile"`
	VMaxClosed     float64     `json:"v_max_closed"`
	VMaxGrid       float64     `json:"v_max_grid"`
	AMaxClosed     float64     `json:"a_max_closed"`
	AMaxGrid       float64     `json:"a_max_grid"`
	JMaxClosed     float64     `json:"j_max_closed"`
	JMaxGrid       float64     `json:"j_max_grid"`
	PeakVelocityAt float64     `json:"v_max_at_theta_deg"`
	PeakAccelAt    float64     `json:"a_max_at_theta_deg"`
}

func (s Spec) closedSlopePeak() float64 {
	switch s.Profile {
	case kin.Cycloid:
		return kin.CycloidPeakSlope
	case kin.Cosine:
		return kin.CosinePeakSlope
	case kin.Parabolic:
		return 2.0
	default:
		return 0
	}
}

func (s Spec) closedAccelPeak() float64 {
	switch s.Profile {
	case kin.Cycloid:
		return kin.CycloidPeakAccelCoeff
	case kin.Cosine:
		return kin.CosinePeakAccelCoeff
	case kin.Parabolic:
		return 4.0
	default:
		return 0
	}
}

func (s Spec) closedJerkPeak() float64 {
	switch s.Profile {
	case kin.Cycloid:
		return kin.CycloidPeakJerkCoeff
	case kin.Cosine:
		return math.Pi * math.Pi * math.Pi / 2
	case kin.Parabolic:
		return 0
	default:
		return 0
	}
}

func (s Spec) closedPeaks() (vMax, aMax, jMax float64) {
	s = OverlayPeakLift(s)
	k := s.Omega / DegToRad(s.BetaDeg)
	h := s.Lift
	return h * k * s.closedSlopePeak(),
		h * k * k * s.closedAccelPeak(),
		h * k * k * k * s.closedJerkPeak()
}

func (s Spec) gridPeaks(pts []Point) (vMax, aMax, jMax, vAt, aAt float64) {
	vMax = 0
	aMax = 0
	jMax = 0
	vAt = 0
	aAt = 0
	for _, p := range pts {
		if math.Abs(p.V) > vMax {
			vMax = math.Abs(p.V)
			vAt = p.ThetaDeg
		}
		if math.Abs(p.A) > aMax {
			aMax = math.Abs(p.A)
			aAt = p.ThetaDeg
		}
		if math.Abs(p.J) > jMax {
			jMax = math.Abs(p.J)
		}
	}
	return vMax, aMax, jMax, vAt, aAt
}

func (s Spec) PeaksWith(pts []Point) Peaks {
	vC, aC, jC := s.closedPeaks()
	p := Peaks{
		Profile:    s.Profile,
		VMaxClosed: vC,
		AMaxClosed: aC,
		JMaxClosed: jC,
	}
	if len(pts) > 0 {
		vG, aG, jG, vAt, aAt := s.gridPeaks(pts)
		p.VMaxGrid = vG
		p.AMaxGrid = aG
		p.JMaxGrid = jG
		p.PeakVelocityAt = vAt
		p.PeakAccelAt = aAt
	}
	return p
}

func (s Spec) Peaks() Peaks {
	return s.PeaksWith(s.CurvePoints())
}
