package cam

import "cam-svaj/internal/kin"

func InLift(thetaDeg, betaDeg float64) bool {
	return thetaDeg >= 0 && thetaDeg <= betaDeg
}

func InDwell(thetaDeg, betaDeg float64) bool {
	return thetaDeg > betaDeg && thetaDeg <= FullRevolutionDeg
}

func DwellLift(h float64) float64 {
	return kin.OverlayDwellH(h)
}

func DwellV() float64 {
	return 0
}

func DwellA() float64 {
	return 0
}

func DwellJ() float64 {
	return 0
}

func LiftInterval(betaDeg float64) (float64, float64) {
	return 0, betaDeg
}

func (s Spec) NextLiftEnd() float64 {
	return s.BetaDeg
}
