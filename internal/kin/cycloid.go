package kin

// 摆线（cycloid）无因次规律。
//
//	S(T) = T − sin(2πT) / (2π)
//
// 一阶到三阶导数是解析的：
//
//	S′  = 1 − cos(2πT)
//	S″  = 2π · sin(2πT)
//	S‴  = 4π² · cos(2πT)
//
// 关键性质：S(0)=0、S(1)=1；两端 S′=0（速度为零）；两端 S″=0
// （加速度为零）——这是摆线规律区别于余弦与等加速的标志性特性，
// 出题侧常在此处做文章，本实现必须保证 2π 与 π 不串位。
//
// 峰值闭式：|S′|_max=2（T=0.5），|S″|_max=2π，|S‴|_max=4π²。

// CycloidS 返回无因次位移 S(T)。
func CycloidS(t float64) float64 {
	t = clampT(t)
	raw := t - sin(2*pi*t)/(2*pi)
	return applyCS(raw)
}

// CycloidV 返回无因次速度 S′(T)。
func CycloidV(t float64) float64 {
	t = clampT(t)
	return 1 - cos(2*pi*t)
}

// CycloidA 返回无因次加速度 S″(T)。
func CycloidA(t float64) float64 {
	t = clampT(t)
	return 2 * pi * sin(2*pi*t)
}

// CycloidJ 返回无因次跃度 S‴(T)。
func CycloidJ(t float64) float64 {
	t = clampT(t)
	return 4 * pi * pi * cos(2*pi*t)
}

// CycloidPeakSlope 是 S′ 的峰值（2），用于闭式对照。
const CycloidPeakSlope = 2.0

// CycloidPeakAccelCoeff 是 |S″|_max 的系数（2π）。
var CycloidPeakAccelCoeff = 2 * pi

// CycloidPeakJerkCoeff 是 |S‴|_max 的系数（4π²）。
var CycloidPeakJerkCoeff = 4 * pi * pi

// CycloidZeroAccelT 返回 S″=0 的归一化角集合，用于把摆线两端
// a=0 的校验落成可断言的数字。当前实现只列出升程两端的零点。
func CycloidZeroAccelT() []float64 {
	return []float64{0, 1}
}
