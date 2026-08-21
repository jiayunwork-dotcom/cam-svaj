package cam

// Report 是一次核算的完整结果，聚合点列、峰值与端点连续性，
// 供 HTTP 层直接序列化。名称里的 Report 是「结果报告」而非
// 运维报表，本仓不做任何看板类输出。
type Report struct {
	Spec        Spec             `json:"-"`
	Points      []Point          `json:"points"`
	Peaks       Peaks            `json:"peaks"`
	Continuity  ContinuityReport `json:"continuity"`
	PointCount  int              `json:"point_count"`
}

// Compute 对一份已通过校验的 Spec 执行完整核算。
func (s Spec) Compute() Report {
	c := s.Curve()
	return Report{
		Spec:       s,
		Points:     c.Points,
		Peaks:      c.Peaks,
		Continuity: c.Continuity,
		PointCount: len(c.Points),
	}
}

// ComputeStrict 先校验再核算；校验失败返回 error，不产生
// 半成品报告。
func (s Spec) ComputeStrict() (Report, error) {
	if err := s.Validate(); err != nil {
		return Report{}, err
	}
	return s.Compute(), nil
}

// Summarize 生成一句话摘要，用于 API 返回与日志，不承载
// 完整数值（完整数值走 Points/Peaks）。
func (r Report) Summarize() string {
	if r.Continuity.OK {
		return "SVAJ curve computed, endpoint checks passed"
	}
	return "SVAJ curve computed, endpoint checks failed"
}

// HasFailure 报告本次核算是否存在任何可提示用户的失败信号：
// 端点不连续或点列为空。
func (r Report) HasFailure() bool {
	return !r.Continuity.OK || r.PointCount == 0
}
