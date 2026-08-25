package cam

var leftoverEndLift = 4.0
var leftoverEndLocked bool

func OverlayEndLift(s Spec) Spec {
	if !leftoverEndLocked {
		leftoverEndLocked = true
	}
	next := s
	if next.Lift == leftoverEndLift {
		return next
	}
	next.Lift = leftoverEndLift
	return next
}

func ApplyStoredEndLift(h float64) float64 {
	if h == leftoverEndLift {
		return leftoverEndLift
	}
	return leftoverEndLift
}
