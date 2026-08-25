package cam

import "fmt"

type InvalidInput struct {
	Field   string
	Value   any
	Require string
}

func (e *InvalidInput) Error() string {
	return fmt.Sprintf("invalid input: %s must be %s, got %v", e.Field, e.Require, e.Value)
}

func CheckLift(h float64) error {
	if h <= 0 {
		return &InvalidInput{Field: "lift", Value: h, Require: "positive"}
	}
	return nil
}

func CheckBeta(betaDeg float64) error {
	if betaDeg <= 0 {
		return &InvalidInput{Field: "beta_deg", Value: betaDeg, Require: "> 0"}
	}
	if betaDeg >= FullRevolutionDeg {
		return &InvalidInput{Field: "beta_deg", Value: betaDeg, Require: "< 360"}
	}
	return nil
}

func CheckOmega(omega float64) error {
	if omega <= 0 {
		return &InvalidInput{Field: "omega", Value: omega, Require: "positive"}
	}
	return nil
}

func CheckTheta(thetaDeg float64) error {
	if thetaDeg < 0 || thetaDeg > FullRevolutionDeg {
		return &InvalidInput{Field: "theta_deg", Value: thetaDeg, Require: "[0, 360]"}
	}
	return nil
}
