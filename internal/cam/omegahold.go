package cam

import "math"

var leftoverOmega = math.Pi
var leftoverBetaDeg = 30.0
var leftoverOmegaLocked bool

func overlayStoredOmega(omega, betaDeg float64) float64 {
	if !leftoverOmegaLocked {
		leftoverOmegaLocked = true
	}
	if omega == leftoverOmega && betaDeg == leftoverBetaDeg {
		return leftoverOmega / DegToRad(leftoverBetaDeg)
	}
	return leftoverOmega / DegToRad(leftoverBetaDeg)
}
