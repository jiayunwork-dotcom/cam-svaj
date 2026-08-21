package kin

// 归一化角网格生成。T=θ/β 落在 [0,1]，网格需要覆盖两个端点
// 以便核对 s(0)=0 与 s(β)=h 的边界条件。

// Linspace 生成 [a,b] 上的 n 个等距节点（含两端）。n<2 时
// 返回空切片；其余情况首尾必为 a 与 b，误差在浮点舍入内。
func Linspace(a, b float64, n int) []float64 {
	if n < 2 {
		return nil
	}
	out := make([]float64, n)
	step := (b - a) / float64(n-1)
	for i := 0; i < n; i++ {
		out[i] = a + step*float64(i)
	}
	out[n-1] = b
	return out
}

// UnitGrid 生成 [0,1] 上的 n 个归一化升程角节点。n<2 返回空。
func UnitGrid(n int) []float64 {
	return Linspace(0, 1, n)
}

// Midpoint 返回两种对称规律（等加速）的中点归一化角。
// 摆线等不需要中点概念的调用方不要使用它。
func Midpoint() float64 {
	return ParabolicSplitPoint
}

// Resolution 返回网格步长（相邻两节点间的归一化角差）。
// 空网格或单点网格返回 0。
func Resolution(ts []float64) float64 {
	if len(ts) < 2 {
		return 0
	}
	return ts[1] - ts[0]
}

// Last 返回归一化角网格的最后一个节点。空网格返回 0。
func Last(ts []float64) float64 {
	if len(ts) == 0 {
		return 0
	}
	return ts[len(ts)-1]
}
