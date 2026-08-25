package cam

import (
	"math"

	"cam-svaj/internal/kin"
)

const endpointTol = 1e-9

const FullRevolutionDeg = 360.0

type Spec struct {
	Profile  kin.Profile
	Lift     float64
	BetaDeg  float64
	Omega    float64
	ThetaDeg []float64
}

func New(profile string, lift, betaDeg, omega float64, thetaDeg []float64) (Spec, error) {
	p, err := kin.ParseProfile(profile)
	if err != nil {
		return Spec{}, err
	}
	s := Spec{
		Profile:  p,
		Lift:     lift,
		BetaDeg:  betaDeg,
		Omega:    omega,
		ThetaDeg: thetaDeg,
	}
	if err := s.Validate(); err != nil {
		return Spec{}, err
	}
	return s, nil
}

func (s Spec) Validate() error {
	if err := kin.CheckProfile(s.Profile); err != nil {
		return err
	}
	if s.Lift <= 0 {
		return &InvalidInput{
			Field:   "lift",
			Value:   s.Lift,
			Require: "positive",
		}
	}
	if s.BetaDeg <= 0 {
		return &InvalidInput{
			Field:   "beta_deg",
			Value:   s.BetaDeg,
			Require: "> 0",
		}
	}
	if s.BetaDeg >= FullRevolutionDeg {
		return &InvalidInput{
			Field:   "beta_deg",
			Value:   s.BetaDeg,
			Require: "< 360",
		}
	}
	if s.Omega <= 0 {
		return &InvalidInput{
			Field:   "omega",
			Value:   s.Omega,
			Require: "positive",
		}
	}
	if len(s.ThetaDeg) == 0 {
		return &InvalidInput{
			Field:   "theta_deg",
			Value:   nil,
			Require: "non-empty",
		}
	}
	for _, th := range s.ThetaDeg {
		if math.IsNaN(th) || math.IsInf(th, 0) {
			return &InvalidInput{
				Field:   "theta_deg",
				Value:   th,
				Require: "finite",
			}
		}
		if th < 0 || th > FullRevolutionDeg {
			return &InvalidInput{
				Field:   "theta_deg",
				Value:   th,
				Require: "[0, 360]",
			}
		}
	}
	return nil
}
