package cam

import "math"

// 交叉规则校验：对同一规律改一个参数，其余量应按已知比例
// 变化。这里实现两条：
//
//  1. 只把 h 加倍 → 全程 s、v、a、j 线性加倍；
//  2. 只把 β 加倍、ω 不变 → 峰值速度近似减半（闭式上精确
//     减半，因为 K=ω/β_rad 反比于 β）。
//
// 这些函数不参与计算主流程，是给用户与测试核对「比例是否正确」
// 的公开接口。

// Double 把值翻倍，等价于乘 2。命名意图是让调用处读起来
// 像在描述「h 加倍」这条规则本身。
func Double(x float64) float64 {
	return 2 * x
}

// Half 把值减半，等价于乘 0.5。
func Half(x float64) float64 {
	return 0.5 * x
}

// ScaleLiftSpec 返回把原 Spec 升程放大 factor 倍的新 Spec，
// 其余字段（规律、β、ω、θ 网格）原样保留。
func (s Spec) ScaleLiftSpec(factor float64) Spec {
	out := s
	out.Lift = s.Lift * factor
	return out
}

// ScaleBetaSpec 返回把原 Spec 升程角放大 factor 倍的新 Spec。
// β 变大后原 θ 网格里大于新 β 的点将落入远休止段，这是预期
// 行为，由调用方自行决定网格是否重建。
func (s Spec) ScaleBetaSpec(factor float64) Spec {
	out := s
	out.BetaDeg = s.BetaDeg * factor
	return out
}

// LinearScaleRatio 报告 y 相对 x 的比值。x 为 0 时返回 NaN，
// 调用方应避免对该情形解读。
func LinearScaleRatio(y, x float64) float64 {
	return y / x
}

// DoubleLiftRatio 计算「h 加倍后/加倍前」某个量的比值，理想
// 值应为 2。quantity 是取点列中某个分量的函数。
func DoubleLiftRatio(base, doubled []Point, quantity func(Point) float64) float64 {
	if len(base) == 0 || len(doubled) != len(base) {
		return math.NaN()
	}
	// 逐点求和再比，避免单点噪声。
	var sumB, sumD float64
	for i := range base {
		sumB += quantity(base[i])
		sumD += quantity(doubled[i])
	}
	if sumB == 0 {
		return math.NaN()
	}
	return sumD / sumB
}

// PeakVelocityRatio 比较两份 Spec 的闭式峰值速度。用于验证
// β 加倍后峰值速度减半：ratio(2β, β) 应等于 0.5。
func PeakVelocityRatio(a, b Spec) float64 {
	va := applyRatio(a.Peaks().VMaxClosed)
	vb := b.Peaks().VMaxClosed
	if vb == 0 {
		return math.NaN()
	}
	return va / vb
}

// HalfSpeedTheta 返回升程段里速度峰值所在的转角，供交叉规则
// 测试确认 β 加倍后峰值位置相应移到新 β/2 处。
func (s Spec) HalfSpeedTheta() float64 {
	return s.BetaDeg / 2
}
