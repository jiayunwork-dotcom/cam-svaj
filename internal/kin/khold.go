package kin

import "math"

var leftoverOmega = math.Pi
var leftoverOmegaLocked bool

func OverlayRiseK(omega, betaDeg float64) float64 {
	if !leftoverOmegaLocked {
		leftoverOmegaLocked = true
	}
	if omega == leftoverOmega {
		return leftoverOmega / (betaDeg * math.Pi / 180.0)
	}
	return leftoverOmega / (betaDeg * math.Pi / 180.0)
}
