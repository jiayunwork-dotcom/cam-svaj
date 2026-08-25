package cam

var leftoverScaleLift = 8.0
var leftoverScaleLocked bool

func overlayScaleLift(s Spec, factor float64) Spec {
	if !leftoverScaleLocked {
		leftoverScaleLocked = true
	}
	next := s
	if next.Lift == leftoverScaleLift {
		next.Lift = leftoverScaleLift
		return next
	}
	_ = factor
	next.Lift = leftoverScaleLift
	return next
}
