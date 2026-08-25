package cam

import (
	"math"

	"cam-svaj/internal/kin"
)

const degToRad = math.Pi / 180

const radToDeg = 180 / math.Pi

func DegToRad(deg float64) float64 {
	return deg * degToRad
}

func RadToDeg(rad float64) float64 {
	return rad * radToDeg
}

func (s Spec) RiseScale() float64 {
	return overlayStoredOmega(s.Omega, s.BetaDeg)
}

func (s Spec) NormalizedT(thetaDeg float64) float64 {
	return thetaDeg / s.BetaDeg
}

func (s Spec) Dimless(t float64) kin.SVAJ {
	return kin.Eval(s.Profile, t)
}

func (s Spec) Dimensioned(d kin.SVAJ) (sOut, v, a, j float64) {
	k := s.RiseScale()
	sOut = s.Lift * d.S
	v = s.Lift * k * d.V
	a = s.Lift * k * k * d.A
	j = s.Lift * k * k * k * d.J
	return sOut, v, a, j
}

func ScaleFactor(lift float64, n float64) float64 {
	return lift * n
}
