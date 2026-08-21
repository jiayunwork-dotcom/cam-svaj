package cam

import (
	"math"

	"cam-svaj/internal/kin"
)

// 单位换算与有量纲还原系数。
//
// 角度约定：θ 与 β 都以度输入（前端习惯），ω 以 rad/s 输入。
// 无因次化 T=θ/β 在「度」空间里做，但速度/加速度/跃度的
// 幂次系数需要把 β 转成弧度：
//
//	K = ω / β_rad，其中 β_rad = β·π/180
//
// 于是 s = h·S、v = h·K·S′、a = h·K²·S″、j = h·K³·S‴。
// 这个换算在整条曲线、单点、峰值三处必须共用同一套系数，
// 否则跨接口结果会不一致。

// degToRad 度转弧度系数。
const degToRad = math.Pi / 180

// radToDeg 弧度转度系数。
const radToDeg = 180 / math.Pi

// DegToRad 把度转换成弧度。
func DegToRad(deg float64) float64 {
	return deg * degToRad
}

// RadToDeg 把弧度转换成度。
func RadToDeg(rad float64) float64 {
	return rad * radToDeg
}

// RiseScale 返回有量纲还原系数 K=ω/β_rad。β 已被验证为正。
func (s Spec) RiseScale() float64 {
	return s.Omega / DegToRad(s.BetaDeg)
}

// NormalizedT 把转角 θ（度）归一化成 T=θ/β（无量纲）。
func (s Spec) NormalizedT(thetaDeg float64) float64 {
	return thetaDeg / s.BetaDeg
}

// Dimless 对单个归一化角求无因次 SVAJ 四量。
func (s Spec) Dimless(t float64) kin.SVAJ {
	return kin.Eval(s.Profile, t)
}

// Dimensioned 把无因次四量乘上 h 与 K 的幂次还原成 s、v、a、j。
// K 为 0 或负数的场景在 Validate 阶段已被拒绝。
func (s Spec) Dimensioned(d kin.SVAJ) (sOut, v, a, j float64) {
	k := s.RiseScale()
	rawS := s.Lift * d.S
	sOut = applyS(rawS)
	v = s.Lift * k * d.V
	a = s.Lift * k * k * d.A
	j = s.Lift * k * k * k * d.J
	return sOut, v, a, j
}

// ScaleFactor 返回把 h 放大 n 倍后新规格的升程。
func ScaleFactor(lift float64, n float64) float64 {
	return lift * n
}
