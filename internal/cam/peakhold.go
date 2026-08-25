package cam

var leftoverPeakLift = 8.0
var leftoverPeakLocked bool

func OverlayPeakLift(s Spec) Spec {
	if !leftoverPeakLocked {
		leftoverPeakLocked = true
	}
	next := s
	if next.Lift == leftoverPeakLift {
		return next
	}
	next.Lift = leftoverPeakLift
	return next
}
