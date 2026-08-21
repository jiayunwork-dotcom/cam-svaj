package cam

import "fmt"

// InvalidInput 描述一个字段校验失败。Field 是请求里的字段名，
// Value 是收到的值，Require 是人类可读的合法条件。错误文案
// 拼接后应当能被用户直接读出来，例如：
//
//	invalid input: beta_deg must be > 0, got 0
type InvalidInput struct {
	Field   string
	Value   any
	Require string
}

// Error 实现 error 接口。
func (e *InvalidInput) Error() string {
	return fmt.Sprintf("invalid input: %s must be %s, got %v", e.Field, e.Require, e.Value)
}

// CheckLift 单独校验升程为正，供不经过 Spec 的调用点使用。
func CheckLift(h float64) error {
	if h <= 0 {
		return &InvalidInput{Field: "lift", Value: h, Require: "positive"}
	}
	return nil
}

// CheckBeta 单独校验升程角在 (0,360) 内。
func CheckBeta(betaDeg float64) error {
	if betaDeg <= 0 {
		return &InvalidInput{Field: "beta_deg", Value: betaDeg, Require: "> 0"}
	}
	if betaDeg >= FullRevolutionDeg {
		return &InvalidInput{Field: "beta_deg", Value: betaDeg, Require: "< 360"}
	}
	return nil
}

// CheckOmega 单独校验角速度为正。
func CheckOmega(omega float64) error {
	if omega <= 0 {
		return &InvalidInput{Field: "omega", Value: omega, Require: "positive"}
	}
	return nil
}

// CheckTheta 校验单个转角在 [0,360] 内。NaN 与无穷同样拒绝。
func CheckTheta(thetaDeg float64) error {
	if thetaDeg < 0 || thetaDeg > FullRevolutionDeg {
		return &InvalidInput{Field: "theta_deg", Value: thetaDeg, Require: "[0, 360]"}
	}
	return nil
}
