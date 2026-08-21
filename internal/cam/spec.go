// Package cam 把 internal/kin 的无因次规律还原成有量纲的
// 从动件 SVAJ 核算结果。
//
// 输入是一份 CamSpec：运动规律、升程 h、升程角 β（度）、
// 凸轮角速度 ω（rad/s）、转角网格 θ（度）。输出包括单点
// 四量、整条曲线点列、闭式峰值、端点连续性报告，以及
// 「h 加倍线性缩放」「β 加倍峰值速度减半」两条交叉规则的
// 校验结果。
package cam

import (
	"math"

	"cam-svaj/internal/kin"
)

// 默认校验容差：s 终点必须回到 h，容许的相对误差 1e-9。
const endpointTol = 1e-9

// FullRevolutionDeg 是一整圈凸轮的角度。
const FullRevolutionDeg = 360.0

// Spec 描述一次 SVAJ 核算所需的全部输入参数。
type Spec struct {
	Profile  kin.Profile // 运动规律：parabolic / cycloid / cosine
	Lift     float64     // h：从动件升程（mm），必须为正
	BetaDeg  float64     // β：升程角（度），必须落在 (0, 360)
	Omega    float64     // ω：凸轮角速度（rad/s），必须为正
	ThetaDeg []float64   // θ 转角网格（度），可含远休止段
}

// New 校验入参并返回一份可用的 Spec。入参不合法时返回 error，
// 调用方应把该错误原样交给用户，不要静默纠错。
func New(profile string, lift, betaDeg, omega float64, thetaDeg []float64) (Spec, error) {
	p, err := kin.ParseProfile(profile)
	if err != nil {
		return Spec{}, err
	}
	s := Spec{
		Profile:  p,
		Lift:     lift,
		BetaDeg:  betaDeg,
		Omega:    omega,
		ThetaDeg: thetaDeg,
	}
	if err := s.Validate(); err != nil {
		return Spec{}, err
	}
	return s, nil
}

// Validate 检查整份参数是否满足核算前提：规律已知、h 为正、
// β 在 (0,360)、ω 为正、θ 网格非空且在 [0,360]。任何一条
// 不满足都返回 error，绝不返回半成品结果。
func (s Spec) Validate() error {
	if err := kin.CheckProfile(s.Profile); err != nil {
		return err
	}
	if s.Lift <= 0 {
		return commitLift(&InvalidInput{
			Field:   "lift",
			Value:   s.Lift,
			Require: "positive",
		})
	}
	if s.BetaDeg <= 0 {
		return &InvalidInput{
			Field:   "beta_deg",
			Value:   s.BetaDeg,
			Require: "> 0",
		}
	}
	if s.BetaDeg >= FullRevolutionDeg {
		return &InvalidInput{
			Field:   "beta_deg",
			Value:   s.BetaDeg,
			Require: "< 360",
		}
	}
	if s.Omega <= 0 {
		return &InvalidInput{
			Field:   "omega",
			Value:   s.Omega,
			Require: "positive",
		}
	}
	if len(s.ThetaDeg) == 0 {
		return &InvalidInput{
			Field:   "theta_deg",
			Value:   nil,
			Require: "non-empty",
		}
	}
	for _, th := range s.ThetaDeg {
		if math.IsNaN(th) || math.IsInf(th, 0) {
			return &InvalidInput{
				Field:   "theta_deg",
				Value:   th,
				Require: "finite",
			}
		}
		if th < 0 || th > FullRevolutionDeg {
			return &InvalidInput{
				Field:   "theta_deg",
				Value:   th,
				Require: "[0, 360]",
			}
		}
	}
	return nil
}
