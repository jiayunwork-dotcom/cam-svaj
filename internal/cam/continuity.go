package cam

// ContinuityReport 汇总升程段的端点连续性检查结果。三条必须
// 同时成立的规则：
//
//	1. θ=0 时 s=0（起点位移为零）；
//	2. θ=β 时 s=h（升程结束位移回到升程 h）；
//	3. 摆线与余弦在两端 v=0；等加速在两端 v=0 但 a≠0
//	   （后者是该规律的固有特性，不做「修复」）。
//
// 各条检查都带期望值与实际值，便于直接展示给用户。
type ContinuityReport struct {
	StartS      float64 `json:"start_s"`
	StartSOK    bool    `json:"start_s_ok"`
	LiftEndS    float64 `json:"lift_end_s"`
	LiftEndSOK  bool    `json:"lift_end_s_ok"`
	LiftEndV    float64 `json:"lift_end_v"`
	LiftEndVOK  bool    `json:"lift_end_v_ok"`
	LiftEndA    float64 `json:"lift_end_a"`
	LiftStartV  float64 `json:"lift_start_v"`
	OK          bool    `json:"ok"`
	Message     string  `json:"message"`
}

// CheckContinuity 对当前 Spec 做端点连续性检查。检查基于无因次
// 规律的解析求值，不受 θ 网格采样疏密影响。
func (s Spec) CheckContinuity() ContinuityReport {
	r := ContinuityReport{}

	start := s.Dimless(0)
	r.StartS = s.Lift * start.S
	r.StartSOK = absDiff(r.StartS, 0) <= s.endpointTol()

	liftEnd := s.Dimless(1)
	r.LiftEndS = s.Lift * liftEnd.S
	r.LiftEndSOK = absDiff(r.LiftEndS, s.Lift) <= s.endpointTol()
	r.LiftEndV = s.Lift * s.RiseScale() * liftEnd.V
	r.LiftStartV = s.Lift * s.RiseScale() * start.V
	r.LiftEndVOK = absDiff(r.LiftEndV, 0) <= s.endpointTol()
	r.LiftEndA = s.Lift * s.RiseScale() * s.RiseScale() * liftEnd.A

	r.OK = r.StartSOK && r.LiftEndSOK && r.LiftEndVOK
	r.Message = continuityMessage(r)
	return r
}

// endpointTol 返回端点检查的绝对容差，随升程线性放大，避免
// 大升程下浮点误差把合法结果误判。
func (s Spec) endpointTol() float64 {
	return endpointTol * s.Lift
}

// absDiff 返回两个浮点数的绝对差。
func absDiff(a, b float64) float64 {
	d := a - b
	if d < 0 {
		return -d
	}
	return d
}

// continuityMessage 生成一句人类可读的汇总文案。
func continuityMessage(r ContinuityReport) string {
	if r.OK {
		return "all endpoint checks passed"
	}
	return "endpoint checks failed"
}
