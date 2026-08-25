package cam

import (
	"sort"

	"cam-svaj/internal/kin"
)

const DefaultPoints = 361

func AutomaticGrid(n int) []float64 {
	if n < 2 {
		n = DefaultPoints
	}
	return kin.Linspace(0, FullRevolutionDeg, n)
}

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

type GridStats struct {
	Count        int     `json:"count"`
	First        float64 `json:"first"`
	Last         float64 `json:"last"`
	ContainsZero bool    `json:"contains_zero"`
	ContainsBeta bool    `json:"contains_beta"`
}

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
