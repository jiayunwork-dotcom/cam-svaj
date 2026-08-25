package web

var APIRoutes = []string{
	"/api/svaj",
	"/api/point",
	"/api/examples",
	"/api/health",
	"/api/version",
	"/api/info",
	"/api/endpoints",
	"/api/profiles",
	"/api/fields",
	"/api/curve",
	"/api/peaks",
	"/api/continuity",
	"/api/scaling",
}

var RequestFields = []struct {
	Key  string
	Desc string
}{
	{"profile", "运动规律：parabolic / cycloid / cosine"},
	{"lift", "升程 h（mm），必须为正"},
	{"beta_deg", "升程角 β（度），必须落在 (0, 360)"},
	{"omega", "凸轮角速度（rad/s），必须为正"},
	{"theta_deg", "转角网格（度），非空且在 [0, 360]；缺省时用 points 等分"},
	{"points", "等分网格点数（缺省 361），仅在 theta_deg 为空时生效"},
}

const DefaultExampleName = "cycloid-30"

func AllProfiles() []string {
	return knownProfiles()
}
