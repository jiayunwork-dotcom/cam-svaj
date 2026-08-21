package cam

// Curve 是整条转角网格的 SVAJ 点列，附带峰值与连续性报告。
type Curve struct {
	Points     []Point // 每个网格角度的四量，与 Spec.ThetaDeg 一一对应
	Peaks      Peaks   // 峰值（闭式）
	Continuity ContinuityReport
}

// Curve 计算整条转角网格的 SVAJ 点列并附带峰值与连续性报告。
// 注意：方法与类型同名，Go 允许，调用处写 s.Curve() 取方法。
func (s Spec) Curve() Curve {
	pts := s.PointsAt(s.ThetaDeg)
	return Curve{
		Points:     pts,
		Peaks:      s.Peaks(),
		Continuity: s.CheckContinuity(),
	}
}

// CurvePoints 只返回点列本身（不带峰值与报告）。
func (s Spec) CurvePoints() []Point {
	return s.PointsAt(s.ThetaDeg)
}

// EmptyPoint 返回一个全零 Point，供空网格场景占位。
func EmptyPoint() Point {
	return Point{}
}
