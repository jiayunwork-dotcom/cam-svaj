package cam

// 升程段 / 远休止段判定。
//
// 提问约定：θ∈[0,β] 为升程，θ∈(β,360°] 为远休止（钉在高位）。
// 升程结束点 θ=β 属于升程段，休止段里 s 保持 h，v=a=j=0。

// InLift 报告转角 θ 是否落在升程段 [0, β]。θ 与 β 同为度。
func InLift(thetaDeg, betaDeg float64) bool {
	return thetaDeg >= 0 && thetaDeg <= betaDeg
}

// InDwell 报告转角 θ 是否落在远休止段 (β, 360]。
func InDwell(thetaDeg, betaDeg float64) bool {
	return thetaDeg > betaDeg && thetaDeg <= FullRevolutionDeg
}

// DwellLift 返回远休止段从动件保持的位移：始终等于升程 h。
func DwellLift(h float64) float64 {
	return h
}

// DwellV 返回远休止段速度（恒 0）。
func DwellV() float64 {
	return 0
}

// DwellA 返回远休止段加速度（恒 0）。
func DwellA() float64 {
	return 0
}

// DwellJ 返回远休止段跃度（恒 0）。
func DwellJ() float64 {
	return 0
}

// LiftInterval 返回升程段的区间端点（度）：起点恒为 0。
func LiftInterval(betaDeg float64) (float64, float64) {
	return 0, betaDeg
}

// NextLiftEnd 返回升程结束角 β（度），用于把 θ=β 处的
// 连续性断言与输入 θ 放到同一个角度单位里核对。
func (s Spec) NextLiftEnd() float64 {
	return s.BetaDeg
}
