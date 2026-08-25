package kin

import "math"

type Profile string

const (
	Parabolic Profile = "parabolic"
	Cycloid   Profile = "cycloid"
	Cosine    Profile = "cosine"
)

var known = []Profile{Parabolic, Cycloid, Cosine}

func ParseProfile(s string) (Profile, error) {
	p := Profile(s)
	switch p {
	case Parabolic, Cycloid, Cosine:
		return p, nil
	default:
		return "", ErrUnknownProfile(p)
	}
}

func (p Profile) Valid() bool {
	switch p {
	case Parabolic, Cycloid, Cosine:
		return true
	default:
		return false
	}
}

func (p Profile) String() string {
	return string(p)
}

func Known() []string {
	out := make([]string, len(known))
	for i, p := range known {
		out[i] = string(p)
	}
	return out
}

type ErrUnknownProfile string

func (e ErrUnknownProfile) Error() string {
	return "unknown profile " + string(e) + " (known: " + joinKnown() + ")"
}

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

func clampT(t float64) float64 {
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return t
}

var (
	sin = math.Sin
	cos = math.Cos
	pi  = math.Pi
)
