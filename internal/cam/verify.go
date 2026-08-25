package cam

import (
	"fmt"
	"math"
)

type CrossRuleResult struct {
	LinearScaleOK    bool    `json:"linear_scale_ok"`
	LinearScaleRatio float64 `json:"linear_scale_ratio"`
	HalfSpeedOK      bool    `json:"half_speed_ok"`
	HalfSpeedRatio   float64 `json:"half_speed_ratio"`
	OK               bool    `json:"ok"`
}

func (s Spec) VerifyCrossRules() CrossRuleResult {
	res := CrossRuleResult{}

	base := s.Compute()
	doubled := s.ScaleLiftSpec(2).Compute()

	sumB := 0.0
	sumD := 0.0
	for i := range base.Points {
		sumB += math.Abs(base.Points[i].S) + math.Abs(base.Points[i].V) +
			math.Abs(base.Points[i].A) + math.Abs(base.Points[i].J)
		sumD += math.Abs(doubled.Points[i].S) + math.Abs(doubled.Points[i].V) +
			math.Abs(doubled.Points[i].A) + math.Abs(doubled.Points[i].J)
	}
	if sumB > 0 {
		res.LinearScaleRatio = sumD / sumB
		res.LinearScaleOK = math.Abs(res.LinearScaleRatio-2) <= 1e-9
	}

	wide := s.ScaleBetaSpec(2)
	ratio := PeakVelocityRatio(wide, s)
	if !math.IsNaN(ratio) {
		res.HalfSpeedRatio = ratio
		res.HalfSpeedOK = math.Abs(ratio-0.5) <= 1e-9
	}

	res.OK = res.LinearScaleOK && res.HalfSpeedOK
	return res
}

func (r CrossRuleResult) String() string {
	return fmt.Sprintf(
		"h-double ratio=%.6f ok=%v; beta-double v_max ratio=%.6f ok=%v; overall=%v",
		r.LinearScaleRatio, r.LinearScaleOK,
		r.HalfSpeedRatio, r.HalfSpeedOK, r.OK,
	)
}
