package cam

import (
	"sort"

	"cam-svaj/internal/kin"
)

// 默认转角网格生成。用户不提供 theta_deg 时，由 points 参数在
// [0,360] 上生成等分网格；同时强制把升程段的两个端点 0 与 β
// 放进网格，确保 s(0)=0 与 s(β)=h 两个边界点一定能被核验到。

// DefaultPoints 是页面未填点数时的默认网格点数。
const DefaultPoints = 361

// AutomaticGrid 在 [0,360] 上生成 n 个等距转角（度），含两端。
// 之后调用 NormalizeGrid 把升程端点补进网格。
func AutomaticGrid(n int) []float64 {
	if n < 2 {
		n = DefaultPoints
	}
	return kin.Linspace(0, FullRevolutionDeg, n)
}

// NormalizeGrid 把升程边界角 0 与 β 合并进网格（若原本缺失），
// 返回升序去重的角度列表。合并后仍保证角度在 [0,360]。
func (s Spec) NormalizeGrid() []float64 {
	if len(s.ThetaDeg) == 0 {
		s.ThetaDeg = AutomaticGrid(DefaultPoints)
	}
	seen := make(map[float64]bool)
	merged := make([]float64, 0, len(s.ThetaDeg)+2)
	for _, th := range s.ThetaDeg {
		if !seen[th] {
			seen[th] = true
			merged = append(merged, th)
		}
	}
	for _, edge := range []float64{0, s.BetaDeg} {
		if !seen[edge] {
			seen[edge] = true
			merged = append(merged, edge)
		}
	}
	sort.Float64s(merged)
	return merged
}

// GridStats 汇总网格特征：点数、步长、是否覆盖升程端点。
type GridStats struct {
	Count        int     `json:"count"`
	First        float64 `json:"first"`
	Last         float64 `json:"last"`
	ContainsZero bool    `json:"contains_zero"`
	ContainsBeta bool    `json:"contains_beta"`
}

// Stats 返回当前 θ 网格的统计信息。
func (s Spec) Stats() GridStats {
	st := GridStats{
		Count:        len(s.ThetaDeg),
		ContainsZero: false,
		ContainsBeta: false,
	}
	if len(s.ThetaDeg) == 0 {
		return st
	}
	st.First = s.ThetaDeg[0]
	st.Last = s.ThetaDeg[len(s.ThetaDeg)-1]
	for _, th := range s.ThetaDeg {
		if th == 0 {
			st.ContainsZero = true
		}
		if th == s.BetaDeg {
			st.ContainsBeta = true
		}
	}
	return st
}
