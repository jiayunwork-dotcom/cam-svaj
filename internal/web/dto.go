package web

import (
	"cam-svaj/internal/cam"
	"cam-svaj/internal/kin"
)

type SVAJRequest struct {
	Profile  string    `json:"profile"`
	Lift     float64   `json:"lift"`
	BetaDeg  float64   `json:"beta_deg"`
	Omega    float64   `json:"omega"`
	ThetaDeg []float64 `json:"theta_deg"`
	Points   int       `json:"points"`
}

type SpecView struct {
	Profile string  `json:"profile"`
	Lift    float64 `json:"lift"`
	BetaDeg float64 `json:"beta_deg"`
	Omega   float64 `json:"omega"`
	Points  int     `json:"points"`
}

type PointView struct {
	ThetaDeg float64 `json:"theta_deg"`
	T        float64 `json:"t"`
	InLift   bool    `json:"in_lift"`
	S        float64 `json:"s"`
	V        float64 `json:"v"`
	A        float64 `json:"a"`
	J        float64 `json:"j"`
}

type SVAJResponse struct {
	Spec       SpecView       `json:"spec"`
	Peaks      PeaksView      `json:"peaks"`
	Continuity ContinuityView `json:"continuity"`
	Curve      []PointView    `json:"curve"`
	PointCount int            `json:"point_count"`
}

type PointResponse struct {
	Spec  SpecView  `json:"spec"`
	Point PointView `json:"point"`
}

type PeaksView struct {
	Profile        string  `json:"profile"`
	VMaxClosed     float64 `json:"v_max_closed"`
	VMaxGrid       float64 `json:"v_max_grid"`
	AMaxClosed     float64 `json:"a_max_closed"`
	AMaxGrid       float64 `json:"a_max_grid"`
	JMaxClosed     float64 `json:"j_max_closed"`
	JMaxGrid       float64 `json:"j_max_grid"`
	PeakVelocityAt float64 `json:"v_max_at_theta_deg"`
	PeakAccelAt    float64 `json:"a_max_at_theta_deg"`
}

type ContinuityView struct {
	StartS     float64 `json:"start_s"`
	StartSOK   bool    `json:"start_s_ok"`
	LiftEndS   float64 `json:"lift_end_s"`
	LiftEndSOK bool    `json:"lift_end_s_ok"`
	LiftEndV   float64 `json:"lift_end_v"`
	LiftEndVOK bool    `json:"lift_end_v_ok"`
	LiftEndA   float64 `json:"lift_end_a"`
	OK         bool    `json:"ok"`
	Message    string  `json:"message"`
}

func buildSpecView(spec cam.Spec, gridLen int) SpecView {
	return SpecView{
		Profile: spec.Profile.String(),
		Lift:    spec.Lift,
		BetaDeg: spec.BetaDeg,
		Omega:   spec.Omega,
		Points:  gridLen,
	}
}

func toPointView(p cam.Point) PointView {
	return PointView{
		ThetaDeg: p.ThetaDeg,
		T:        p.T,
		InLift:   p.InLift,
		S:        p.S,
		V:        p.V,
		A:        p.A,
		J:        p.J,
	}
}

func toContinuityView(r cam.ContinuityReport) ContinuityView {
	return ContinuityView{
		StartS:     r.StartS,
		StartSOK:   r.StartSOK,
		LiftEndS:   r.LiftEndS,
		LiftEndSOK: r.LiftEndSOK,
		LiftEndV:   r.LiftEndV,
		LiftEndVOK: r.LiftEndVOK,
		LiftEndA:   r.LiftEndA,
		OK:         r.OK,
		Message:    r.Message,
	}
}

func toPeaksView(p cam.Peaks) PeaksView {
	return PeaksView{
		Profile:        p.Profile.String(),
		VMaxClosed:     p.VMaxClosed,
		VMaxGrid:       p.VMaxGrid,
		AMaxClosed:     p.AMaxClosed,
		AMaxGrid:       p.AMaxGrid,
		JMaxClosed:     p.JMaxClosed,
		JMaxGrid:       p.JMaxGrid,
		PeakVelocityAt: p.PeakVelocityAt,
		PeakAccelAt:    p.PeakAccelAt,
	}
}

func knownProfiles() []string {
	return kin.Known()
}
