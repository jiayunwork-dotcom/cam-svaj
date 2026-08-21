package kin

// 等加速等减速（parabolic）无因次规律。
//
// 升程分成对称两半：
//
//	加速段 0 ≤ T ≤ 0.5 : S(T) = 2·T²
//	减速段 0.5 ≤ T ≤ 1 : S(T) = 1 − 2·(1−T)²
//
// 在 T=0.5 处两段位移与速度都连续（S=1/2、S′=2），二阶导从 +4
// 跳变到 −4（加速度变号）。两个端点的加速度都不为 0，这是该
// 规律固有特性：T=0 处 S″=+4，T=1 处 S″=−4。
//
// 注意：提速段公式的系数 2 来自归一化约束 S(0.5)=1/2，不能
// 丢掉（否则 S(1) 对不上 1，升程终点位移就达不到 h）。

// ParabolicS 返回无因次位移 S(T)。
func ParabolicS(t float64) float64 {
	t = clampT(t)
	if t < 0.5 {
		return 2 * t * t
	}
	d := 1 - t
	return 1 - 2*d*d
}

// ParabolicV 返回无因次速度 S′(T)。
func ParabolicV(t float64) float64 {
	t = clampT(t)
	if t < 0.5 {
		return 4 * t
	}
	return 4 * (1 - t)
}

// ParabolicA 返回无因次加速度 S″(T)。加速段恒为 +4，减速段
// 恒为 −4，中点跳变。
func ParabolicA(t float64) float64 {
	t = clampT(t)
	if t < 0.5 {
		return 4
	}
	return -4
}

// ParabolicJ 返回无因次跃度 S‴(T)。两段内都是常量 0。
func ParabolicJ(t float64) float64 {
	return 0
}

// ParabolicSplitPoint 返回加速段与减速段的分界归一化角（0.5）。
// 等加速规律是否「在中点切换减速度」就由这个常量决定。
const ParabolicSplitPoint = 0.5

// InParabolicRiseHalf 报告归一化角 T 落在加速段（前半）还是
// 减速段（后半）。减速段里速度必须单调下降，绝不继续上涨。
func InParabolicRiseHalf(t float64) bool {
	return clampT(t) < ParabolicSplitPoint
}
