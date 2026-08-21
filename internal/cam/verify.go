package cam

import (
	"fmt"
	"math"
)

// 交叉规则聚合校验。提问钉死两条必须同时成立的规则：
//
//	1. 只把 h 加倍，全程 s、v、a、j 线性加倍；
//	2. 只把 β 加倍、ω 不变，峰值速度近似减半。
//
// 这里把两条规则合成一个可整体断言的结果对象，页面与测试
// 用一个入口就能看到「两条交叉规则是否都成立」。

// CrossRuleResult 是一次交叉规则校验的结果。
type CrossRuleResult struct {
	LinearScaleOK   bool    `json:"linear_scale_ok"`
	LinearScaleRatio float64 `json:"linear_scale_ratio"` // 期望 2
	HalfSpeedOK     bool    `json:"half_speed_ok"`
	HalfSpeedRatio  float64 `json:"half_speed_ratio"` // 期望 0.5
	OK              bool    `json:"ok"`
}

// VerifyCrossRules 对当前 Spec 校验两条交叉规则，返回结果。
// 校验不修改任何数据，纯只读对照。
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

// String 实现 Stringer，便于日志输出。
func (r CrossRuleResult) String() string {
	return fmt.Sprintf(
		"h-double ratio=%.6f ok=%v; beta-double v_max ratio=%.6f ok=%v; overall=%v",
		r.LinearScaleRatio, r.LinearScaleOK,
		r.HalfSpeedRatio, r.HalfSpeedOK, r.OK,
	)
}
