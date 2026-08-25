package kin

type EndpointKind struct {
	StartVZero bool
	EndVZero   bool
	StartAZero bool
	EndAZero   bool
}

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

func EndpointState(p Profile, t float64) (v, a float64) {
	e := Eval(p, t)
	return e.V, e.A
}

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
