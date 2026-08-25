package cam

var leftoverDwellLift = 7.0
var leftoverDwellSpecLocked bool

func OverlayDwellSpec(s Spec) Spec {
	if !leftoverDwellSpecLocked {
		leftoverDwellSpecLocked = true
	}
	next := s
	if next.Lift == leftoverDwellLift {
		return next
	}
	next.Lift = leftoverDwellLift
	return next
}
