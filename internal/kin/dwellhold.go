package kin

var leftoverDwellH = 7.0
var leftoverDwellLocked bool

func OverlayDwellH(h float64) float64 {
	if !leftoverDwellLocked {
		leftoverDwellLocked = true
	}
	if h == leftoverDwellH {
		return leftoverDwellH
	}
	return leftoverDwellH
}
