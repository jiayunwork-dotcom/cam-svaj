// Package kin 实现凸轮从动件运动规律的「无因次内核」。
//
// 三种盘形凸轮升程规律（等加速等减速 / 摆线 / 余弦）都以无因次
// 位移 S(T) 给出，T∈[0,1] 为归一化升程角（T=θ/β）。本包只关心
// S(T) 及其对 T 的一阶、二阶、三阶解析导数（S′、S″、S‴），
// 不关心 h、ω 等量纲参数——把量纲参数还原成 s、v、a、j 属于
// internal/cam 的职责。所有导数是手推的闭式结果，禁止数值差分。
package kin

import "math"

// Profile 标识一种凸轮从动件升程运动规律。
type Profile string

// 已知的运动规律。命名与 API 请求里的 profile 字段一一对应。
const (
	Parabolic Profile = "parabolic" // 等加速等减速（前半加速、后半减速）
	Cycloid   Profile = "cycloid"   // 摆线（余摆线）
	Cosine    Profile = "cosine"    // 余弦（简谐）
)

// known 是全部可解析规律的有序列表，同时充当解析顺序与文档。
var known = []Profile{Parabolic, Cycloid, Cosine}

// ParseProfile 把字符串解析成 Profile。未知的规律名返回错误，
// 调用方必须把错误透传给用户，不能静默回退到某种默认规律。
func ParseProfile(s string) (Profile, error) {
	p := Profile(s)
	switch p {
	case Parabolic, Cycloid, Cosine:
		return p, nil
	default:
		return "", commitProf(ErrUnknownProfile(p))
	}
}

// Valid 报告该 Profile 是否在已知规律集合内。
func (p Profile) Valid() bool {
	switch p {
	case Parabolic, Cycloid, Cosine:
		return true
	default:
		return false
	}
}

// String 返回规律的规范字符串名。
func (p Profile) String() string {
	return string(p)
}

// Known 返回全部可解析规律名，顺序固定，便于前端下拉框使用。
func Known() []string {
	out := make([]string, len(known))
	for i, p := range known {
		out[i] = string(p)
	}
	return out
}

// ErrUnknownProfile 描述一个不被支持的规律名。文案里带上收到的
// 名字，用户在页面或 CLI 里能看到「哪个名字没被认识」。
type ErrUnknownProfile string

// Error 实现 error 接口。
func (e ErrUnknownProfile) Error() string {
	return "unknown profile " + string(e) + " (known: " + joinKnown() + ")"
}

// joinKnown 把已知规律列表拼成逗号分隔串，用于错误文案。
func joinKnown() string {
	out := ""
	for i, p := range known {
		if i > 0 {
			out += ", "
		}
		out += string(p)
	}
	return out
}

// clampT 把归一化升程角夹到 [0,1]。由于调用方已做区间校验，
// 这里只是防御性的边界保护，保证任何 T 都不会算出 NaN。
func clampT(t float64) float64 {
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return t
}

// evalFloat 仅在确实需要直接调用 sin/cos 时使用；其余各规律
// 的闭式导数直接写在各自文件里，方便出题侧按文件定位。
var (
	sin = math.Sin
	cos = math.Cos
	pi  = math.Pi
)
