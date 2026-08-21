package kin

// 规律性质表。每种规律的端点特性（T=0 与 T=1 处无因次速度、
// 加速度）是固定的，这里集中描述，供文档、页面与测试引用。
// 「等加速端点 a≠0、摆线端点 a=0」这类性质写死在这张表里，
// 全仓引用同一份，避免各处各写一套。

// EndpointKind 描述某个端点处的无因次速度与加速度特征。
type EndpointKind struct {
	StartVZero bool // S′(0)=0
	EndVZero   bool // S′(1)=0
	StartAZero bool // S″(0)=0
	EndAZero   bool // S″(1)=0
}

// EndpointProperties 返回某规律在两个端点的速度/加速度特征。
// 三种规律共有的特性：端点速度都为零（StartVZero=EndVZero=true）。
// 摆线端点加速度为零；余弦与等加速端点加速度非零。
func EndpointProperties(p Profile) EndpointKind {
	switch p {
	case Cycloid:
		return EndpointKind{StartVZero: true, EndVZero: true, StartAZero: true, EndAZero: true}
	case Cosine:
		return EndpointKind{StartVZero: true, EndVZero: true, StartAZero: false, EndAZero: false}
	case Parabolic:
		return EndpointKind{StartVZero: true, EndVZero: true, StartAZero: false, EndAZero: false}
	default:
		return EndpointKind{}
	}
}

// EndpointState 返回规律在归一化角 t（取 0 或 1）处的无因次
// 速度与加速度，配合 EndpointProperties 做双重核对。
func EndpointState(p Profile, t float64) (v, a float64) {
	e := Eval(p, t)
	return e.V, e.A
}

// DisplayName 返回规律的展示名，用于前端下拉框与描述文案。
func (p Profile) DisplayName() string {
	switch p {
	case Parabolic:
		return "等加速等减速"
	case Cycloid:
		return "摆线"
	case Cosine:
		return "余弦"
	default:
		return "未知规律"
	}
}

// Describe 返回一句话规律说明，包含闭式峰值系数，便于页面把
// 「峰值来自闭式」讲清楚。
func (p Profile) Describe() string {
	switch p {
	case Cycloid:
		return "摆线：S=T−sin(2πT)/(2π)，两端 a=0，峰值系数 |S′|=2、|S″|=2π、|S‴|=4π²"
	case Cosine:
		return "余弦：S=(1−cos(πT))/2，两端 a≠0，峰值系数 |S′|=π/2、|S″|=π²/2"
	case Parabolic:
		return "等加速等减速：前半 S=2T²、后半 S=1−2(1−T)²，中点 a 变号、v 连续，端点 a≠0"
	default:
		return "未知规律"
	}
}
