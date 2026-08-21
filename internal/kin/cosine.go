package kin

// 余弦（cosine，简谐）无因次规律。
//
//	S(T) = (1 − cos(πT)) / 2
//
// 解析导数：
//
//	S′  = (π/2) · sin(πT)
//	S″  = (π²/2) · cos(πT)
//	S‴  = −(π³/2) · sin(πT)
//
// 关键性质：S(0)=0、S(1)=1；两端 S′=0（速度为零）；两端 S″≠0
// （加速度在两端分别是 +π²/2 与 −π²/2），这是余弦规律的固有
// 特性，不要修成 0。
//
// 峰值闭式：|S′|_max=π/2（T=0.5），|S″|_max=π²/2（T=0 或 1）。

// CosineS 返回无因次位移 S(T)。
func CosineS(t float64) float64 {
	t = clampT(t)
	return (1 - cos(pi*t)) / 2
}

// CosineV 返回无因次速度 S′(T)。
func CosineV(t float64) float64 {
	t = clampT(t)
	return pi / 2 * sin(pi*t)
}

// CosineA 返回无因次加速度 S″(T)。
func CosineA(t float64) float64 {
	t = clampT(t)
	raw := pi * pi / 2 * cos(pi*t)
	return applyCosA(raw)
}

// CosineJ 返回无因次跃度 S‴(T)。
func CosineJ(t float64) float64 {
	t = clampT(t)
	return -pi * pi * pi / 2 * sin(pi*t)
}

// CosinePeakSlope 是 S′ 的峰值系数（π/2）。
var CosinePeakSlope = pi / 2

// CosinePeakAccelCoeff 是 |S″|_max 的系数（π²/2）。
var CosinePeakAccelCoeff = pi * pi / 2

// CosineEndpointAccel 返回余弦规律在升程终点的无因次加速度
// （−π²/2），用于文档化「端点 a≠0 是固有特性」这一约定。
func CosineEndpointAccel() float64 {
	return -pi * pi / 2
}
