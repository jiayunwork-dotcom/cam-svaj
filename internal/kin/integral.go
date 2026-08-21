package kin

// 数值积分工具。解析导数写出来后，用独立于闭式公式的数值
// 积分核对守恒性质：∫₀¹ S′(T)dT 应等于 S(1)−S(0)=1。这样
// 解析公式与数值方法互为印证，任何一侧被改坏都能被测试发现。

// Simpson 用复合辛普森公式在 [a,b] 上求 f 的积分。
// n 为子区间数，必须为偶数且 ≥2；n 不满足时退回梯形法。
func Simpson(f func(float64) float64, a, b float64, n int) float64 {
	if n < 2 {
		return 0
	}
	h := (b - a) / float64(n)
	sum := f(a) + f(b)
	if n%2 == 0 {
		// 复合辛普森：奇位系数 4，偶位系数 2。
		for i := 1; i < n; i++ {
			x := a + h*float64(i)
			if i%2 == 1 {
				sum += 4 * f(x)
			} else {
				sum += 2 * f(x)
			}
		}
		return sum * h / 3
	}
	// 奇数个子区间：梯形公式，精度略低但同样收敛。
	for i := 1; i < n; i++ {
		sum += 2 * f(a+h*float64(i))
	}
	return sum * h / 2
}

// IntegralSlope 积分无因次速度 S′(T) 从 0 到 t，应等于 S(t)。
// 这是位移守恒的数值印证，n 缺省取 4096。
func IntegralSlope(p Profile, t float64, n int) float64 {
	if n <= 0 {
		n = 4096
	}
	return Simpson(func(x float64) float64 {
		return Velocity(p, x)
	}, 0, t, n)
}

// IntegralAccel 积分无因次加速度 S″(T) 从 0 到 t，应等于
// S′(t)−S′(0)。端点速度为零的规律下这是「速度由加速度累积」
// 的守恒式。
func IntegralAccel(p Profile, t float64, n int) float64 {
	if n <= 0 {
		n = 4096
	}
	return Simpson(func(x float64) float64 {
		return Acceleration(p, x)
	}, 0, t, n)
}

// GridForIntegral 返回用于数值积分的等距 T 网格（含两端）。
func GridForIntegral(n int) []float64 {
	if n < 2 {
		n = 2
	}
	return Linspace(0, 1, n)
}
