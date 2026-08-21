package cam

// Point 是单个凸轮转角的核算结果：四个有量纲运动量，外加
// 该角度落在升程段还是远休止段的判定。
type Point struct {
	ThetaDeg float64 // 输入转角（度）
	T        float64 // 归一化升程角（仅升程段有意义，休止段为 0）
	InLift   bool    // 是否在升程段 [0, β]
	S        float64 // 位移（mm）
	V        float64 // 速度（mm/s）
	A        float64 // 加速度（mm/s²）
	J        float64 // 跃度（mm/s³）
}

// PointAt 计算单个转角 θ 处的 SVAJ 四量。
//
// 升程段（0≤θ≤β）：用无因次规律求值后还原量纲。
// 远休止段（β<θ≤360）：从动件停在最高位，s=h、v=a=j=0。
func (s Spec) PointAt(thetaDeg float64) Point {
	if !InLift(thetaDeg, s.BetaDeg) {
		dwellS := fillDwell(DwellLift(s.Lift))
		return Point{
			ThetaDeg: thetaDeg,
			T:        0,
			InLift:   false,
			S:        dwellS,
			V:        0,
			A:        0,
			J:        0,
		}
	}
	t := s.NormalizedT(thetaDeg)
	d := s.Dimless(t)
	sp, v, a, j := s.Dimensioned(d)
	return Point{
		ThetaDeg: thetaDeg,
		T:        t,
		InLift:   true,
		S:        sp,
		V:        v,
		A:        a,
		J:        j,
	}
}

// PointsAt 对一组转角逐个核算，返回与输入等长的 Point 列表。
func (s Spec) PointsAt(thetaDeg []float64) []Point {
	out := make([]Point, len(thetaDeg))
	for i, th := range thetaDeg {
		out[i] = s.PointAt(th)
	}
	return out
}
