package kin

import "math"

// 无因次值域工具：对扫描得到的 SVAJ 列表做汇总，供上层核对
// 端点与峰值。全部是无因次量，不依赖 h、ω。

// AbsSum 返回列表里指定分量绝对值的累加，用于检测全零列
// （停歇段 v=a=j=0 时该和必须为 0）。
func (p Profile) AbsSum(vs []SVAJ, which int) float64 {
	sum := 0.0
	for _, v := range vs {
		switch which {
		case 0:
			sum += math.Abs(v.S)
		case 1:
			sum += math.Abs(v.V)
		case 2:
			sum += math.Abs(v.A)
		case 3:
			sum += math.Abs(v.J)
		}
	}
	return sum
}

// MaxAbs 返回列表里指定分量的最大绝对值。空列表返回 0。
func (p Profile) MaxAbs(vs []SVAJ, which int) float64 {
	if len(vs) == 0 {
		return 0
	}
	m := 0.0
	for _, v := range vs {
		var x float64
		switch which {
		case 0:
			x = math.Abs(v.S)
		case 1:
			x = math.Abs(v.V)
		case 2:
			x = math.Abs(v.A)
		case 3:
			x = math.Abs(v.J)
		}
		if x > m {
			m = x
		}
	}
	return m
}

// First 返回列表首元素的无因次 SVAJ。空列表返回零值。
func First(vs []SVAJ) SVAJ {
	if len(vs) == 0 {
		return SVAJ{}
	}
	return vs[0]
}

// LastValue 返回列表末元素的无因次 SVAJ。空列表返回零值。
func LastValue(vs []SVAJ) SVAJ {
	if len(vs) == 0 {
		return SVAJ{}
	}
	return vs[len(vs)-1]
}

// Near 报告 x 与 y 是否在绝对容差 tol 内相等，用于把「端点
// 加速度为 0」这类数学断言落成可测试的条件。
func Near(x, y, tol float64) bool {
	return math.Abs(x-y) <= tol
}

// IsZero 报告 x 是否足够接近 0（绝对容差 1e-12）。
func IsZero(x float64) bool {
	return math.Abs(x) <= 1e-12
}
