package web

import (
	"cam-svaj/internal/cam"
	"cam-svaj/internal/kin"
)

// SVAJRequest 是 POST /api/svaj 与 POST /api/point 共用的
// 请求体。字段名与第 1 轮提问里的输入一一对应：profile（规律）、
// lift（h）、beta_deg（β）、omega（ω）、theta_deg（θ 网格）。
//
// points 是可选项：不传 theta_deg 时用它在 [0,360] 内生成等分
// 网格；传了 theta_deg 则 points 被忽略。
type SVAJRequest struct {
	Profile  string    `json:"profile"`
	Lift     float64   `json:"lift"`
	BetaDeg  float64   `json:"beta_deg"`
	Omega    float64   `json:"omega"`
	ThetaDeg []float64 `json:"theta_deg"`
	Points   int       `json:"points"`
}

// SpecView 是 Spec 的回显视图，让用户确认后端收到的参数。
type SpecView struct {
	Profile string `json:"profile"`
	Lift    float64 `json:"lift"`
	BetaDeg float64 `json:"beta_deg"`
	Omega   float64 `json:"omega"`
	Points  int    `json:"points"`
}

// PointView 是单个转角的核算结果。
type PointView struct {
	ThetaDeg float64 `json:"theta_deg"`
	T        float64 `json:"t"`
	InLift   bool    `json:"in_lift"`
	S        float64 `json:"s"`
	V        float64 `json:"v"`
	A        float64 `json:"a"`
	J        float64 `json:"j"`
}

// SVAJResponse 是 POST /api/svaj 的成功响应：回显、点列、峰值、
// 端点连续性检查。
type SVAJResponse struct {
	Spec       SpecView            `json:"spec"`
	Peaks      PeaksView           `json:"peaks"`
	Continuity ContinuityView      `json:"continuity"`
	Curve      []PointView         `json:"curve"`
	PointCount int                 `json:"point_count"`
}

// PointResponse 是 POST /api/point 的成功响应：单个转角的四量。
type PointResponse struct {
	Spec   SpecView  `json:"spec"`
	Point  PointView `json:"point"`
}

// PeaksView 是峰值视图，同时带闭式参考值与网格实测值。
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

// ContinuityView 是端点连续性检查的视图。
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

// buildSpecView 把 cam.Spec 压成 SpecView。
func buildSpecView(spec cam.Spec, gridLen int) SpecView {
	return SpecView{
		Profile: spec.Profile.String(),
		Lift:    spec.Lift,
		BetaDeg: spec.BetaDeg,
		Omega:   spec.Omega,
		Points:  gridLen,
	}
}

// toPointView 把 cam.Point 压成 PointView。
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

// toContinuityView 把 cam.ContinuityReport 压成 ContinuityView。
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

// toPeaksView 把 cam.Peaks 压成 PeaksView。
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

// knownProfiles 导出全部规律名，供 /api/examples 与文档使用。
func knownProfiles() []string {
	return kin.Known()
}
