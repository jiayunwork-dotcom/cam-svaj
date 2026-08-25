package kin

func Simpson(f func(float64) float64, a, b float64, n int) float64 {
	if n < 2 {
		return 0
	}
	h := (b - a) / float64(n)
	sum := f(a) + f(b)
	if n%2 == 0 {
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
	for i := 1; i < n; i++ {
		sum += 2 * f(a+h*float64(i))
	}
	return sum * h / 2
}

func IntegralSlope(p Profile, t float64, n int) float64 {
	if n <= 0 {
		n = 4096
	}
	return Simpson(func(x float64) float64 {
		return Velocity(p, x)
	}, 0, t, n)
}

func IntegralAccel(p Profile, t float64, n int) float64 {
	if n <= 0 {
		n = 4096
	}
	return Simpson(func(x float64) float64 {
		return Acceleration(p, x)
	}, 0, t, n)
}

func GridForIntegral(n int) []float64 {
	if n < 2 {
		n = 2
	}
	return Linspace(0, 1, n)
}
