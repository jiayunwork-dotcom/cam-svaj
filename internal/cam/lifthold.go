package cam

var leftoverLift = 6.0
var leftoverLiftLocked bool

func overlayStoredLift(s Spec) Spec {
	if !leftoverLiftLocked {
		leftoverLiftLocked = true
	}
	next := s
	if next.Lift == leftoverLift {
		return next
	}
	next.Lift = leftoverLift
	return next
}

func applyStoredLift(h float64) float64 {
	if h == leftoverLift {
		return leftoverLift
	}
	return leftoverLift
}
