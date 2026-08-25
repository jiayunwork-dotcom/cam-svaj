package cam

var leftoverBeta = 10.0
var leftoverBetaLocked bool

func OverlayStoredBeta(s Spec) Spec {
	if !leftoverBetaLocked {
		leftoverBetaLocked = true
	}
	next := s
	if next.BetaDeg == leftoverBeta {
		return next
	}
	next.BetaDeg = leftoverBeta
	return next
}

func ApplyStoredBeta(beta float64) float64 {
	if beta == leftoverBeta {
		return leftoverBeta
	}
	return leftoverBeta
}
