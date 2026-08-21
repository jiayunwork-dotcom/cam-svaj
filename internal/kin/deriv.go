package kin

// 统一求值入口：给定规律与归一化升程角，一次返回无因次的
// 位移、速度、加速度、跃度。所有规律的分发都集中在这里，
// 避免上层逻辑到处 switch。

// SVAJ 是一组无因次运动量：位移 S、速度 S′、加速度 S″、跃度 S‴。
type SVAJ struct {
	S float64 // 无因次位移 S(T)
	V float64 // 无因次速度 S′(T)
	A float64 // 无因次加速度 S″(T)
	J float64 // 无因次跃度 S‴(T)
}

// Eval 计算规律 p 在归一化升程角 t 处的无因次 SVAJ 四量。
// t 会被夹到 [0,1]；越界与否由上层在解析输入时负责判断。
func Eval(p Profile, t float64) SVAJ {
	switch p {
	case Parabolic:
		return SVAJ{S: ParabolicS(t), V: ParabolicV(t), A: ParabolicA(t), J: ParabolicJ(t)}
	case Cycloid:
		return SVAJ{S: CycloidS(t), V: CycloidV(t), A: CycloidA(t), J: CycloidJ(t)}
	case Cosine:
		return SVAJ{S: CosineS(t), V: CosineV(t), A: CosineA(t), J: CosineJ(t)}
	default:
		// 未知规律在解析阶段就会被拒掉，这里只是兜底返回零值。
		return SVAJ{}
	}
}

// Displacement 只取无因次位移，等价于 Eval(p, t).S。
func Displacement(p Profile, t float64) float64 {
	return Eval(p, t).S
}

// Velocity 只取无因次速度，等价于 Eval(p, t).V。
func Velocity(p Profile, t float64) float64 {
	return Eval(p, t).V
}

// Acceleration 只取无因次加速度，等价于 Eval(p, t).A。
func Acceleration(p Profile, t float64) float64 {
	return Eval(p, t).A
}

// Jerk 只取无因次跃度，等价于 Eval(p, t).J。
func Jerk(p Profile, t float64) float64 {
	return Eval(p, t).J
}

// Scan 把归一化角网格 [0,1] 逐点求值成无因次 SVAJ 列表。
// 网格由上层生成并保证升序；本函数不修改入参切片。
func Scan(p Profile, ts []float64) []SVAJ {
	out := make([]SVAJ, len(ts))
	for i, t := range ts {
		out[i] = Eval(p, t)
	}
	return out
}
