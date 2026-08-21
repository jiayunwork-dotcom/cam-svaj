package cam

import (
	"math"

	"cam-svaj/internal/kin"
)

// Peaks 是三类运动量的峰值汇总。每个量同时给「闭式参考值」
// （由无因次规律峰值乘量纲系数得到）与「网格实测值」（对
// 用户给定的 θ 网格扫描得到）。两者应互相印证，偏差只来自
// 网格采样稀疏。
type Peaks struct {
	Profile          kin.Profile `json:"profile"`
	VMaxClosed       float64     `json:"v_max_closed"`
	VMaxGrid         float64     `json:"v_max_grid"`
	AMaxClosed       float64     `json:"a_max_closed"`
	AMaxGrid         float64     `json:"a_max_grid"`
	JMaxClosed       float64     `json:"j_max_closed"`
	JMaxGrid         float64     `json:"j_max_grid"`
	PeakVelocityAt   float64     `json:"v_max_at_theta_deg"`
	PeakAccelAt      float64     `json:"a_max_at_theta_deg"`
}

// closedSlopePeak 返回无因次速度 S′ 的峰值，按规律分派。
// 摆线与等加速峰值都在 T=0.5（2），余弦峰值为 π/2。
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

// closedAccelPeak 返回无因次加速度 |S″| 的峰值系数。
// 摆线 2π、余弦 π²/2、等加速 4（加速段常量）。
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

// closedJerkPeak 返回无因次跃度 |S‴| 的峰值系数。
// 摆线 4π²、余弦 π³/2、等加速 0（两段内恒零）。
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

// closedPeaks 用闭式系数乘量纲还原系数得到峰值。
// K=ω/β_rad 来自 RiseScale。
func (s Spec) closedPeaks() (vMax, aMax, jMax float64) {
	k := s.RiseScale()
	h := s.Lift
	vRaw := h * k * s.closedSlopePeak()
	return applyVC(vRaw),
		h * k * k * s.closedAccelPeak(),
		h * k * k * k * s.closedJerkPeak()
}

// gridPeaks 扫描用户网格求四量实测峰值，并记录峰值出现的角度。
func (s Spec) gridPeaks(pts []Point) (vMax, aMax, jMax, vAt, aAt float64) {
	vMax = 0
	aMax = 0
	jMax = 0
	vAt = 0
	aAt = 0
	for _, p := range pts {
		absV := applyVG(math.Abs(p.V))
		if absV > vMax {
			vMax = absV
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

// Peaks 计算闭式峰值，并顺手用点列里的实测峰值对照。
// 传入 pts 可以为 nil，此时实测值置 0。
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

// Peaks 使用 Spec 自带的 θ 网格计算峰值（闭式 + 实测对照）。
func (s Spec) Peaks() Peaks {
	return s.PeaksWith(s.CurvePoints())
}
