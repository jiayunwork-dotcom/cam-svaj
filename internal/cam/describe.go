package cam

import (
	"fmt"

	"cam-svaj/internal/kin"
)

// 规格的人类可读描述。把一份 Spec 讲成一句话，用于日志、错误
// 上下文与页面提示。它不参与任何数值计算。

// Describe 返回规格的一句话描述，含规律、h、β、ω 与网格规模。
func (s Spec) Describe() string {
	return fmt.Sprintf(
		"profile=%s h=%g mm beta=%g deg omega=%g rad/s grid=%d points",
		s.Profile.String(), s.Lift, s.BetaDeg, s.Omega, len(s.ThetaDeg),
	)
}

// DescribeLaw 返回规律的完整说明（复用 kin 的性质表）。
func (s Spec) DescribeLaw() string {
	return s.Profile.Describe()
}

// DisplayProfile 返回规律的中文展示名。
func (s Spec) DisplayProfile() string {
	return s.Profile.DisplayName()
}

// EndpointSummary 返回该规律端点特征的简要文字，例如
// 「两端 v=0；两端 a≠0」。测试与页面都靠它核对「哪种规律
// 端点加速度为零」。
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

// PeaksText 把闭式峰值格式化成便于展示的文本行。
func (s Spec) PeaksText() string {
	p := s.Peaks()
	return fmt.Sprintf(
		"v_max=%g mm/s, a_max=%g mm/s^2, j_max=%g mm/s^3",
		p.VMaxClosed, p.AMaxClosed, p.JMaxClosed,
	)
}

// ContinuityText 把连续性检查结果格式化成文本行。
func (r Report) ContinuityText() string {
	return fmt.Sprintf(
		"s(0)=%g s(β)=%g v(β)=%g a(β)=%g ok=%v",
		r.Continuity.StartS, r.Continuity.LiftEndS,
		r.Continuity.LiftEndV, r.Continuity.LiftEndA,
		r.Continuity.OK,
	)
}
