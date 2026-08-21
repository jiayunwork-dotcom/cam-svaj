package web

// 路由与请求文档。所有路由路径与请求字段的定义集中在这里，
// 页面 README 与测试引用同一份字符串，避免「文档说一套、
// 代码走一套」。

// APIRoutes 是全部公开路由的固定列表。
var APIRoutes = []string{
	"/api/svaj",
	"/api/point",
	"/api/examples",
}

// RequestFields 是 /api/svaj 与 /api/point 共用请求体的字段说明。
// 顺序即文档展示顺序。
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

// DefaultExampleName 是内置算例的名字（example/cycloid-30.json）。
const DefaultExampleName = "cycloid-30"

// AllProfiles 返回全部规律名，供 API 使用者拼请求。
func AllProfiles() []string {
	return knownProfiles()
}
