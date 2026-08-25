package kin

import "fmt"

func ValidT(t float64) bool {
	return t >= 0 && t <= 1
}

type ErrT struct {
	T     float64
	Lower float64
	Upper float64
}

func (e ErrT) Error() string {
	return fmt.Sprintf(
		"normalized angle %g outside [%g, %g]",
		e.T, e.Lower, e.Upper,
	)
}

func CheckT(t float64) error {
	if !ValidT(t) {
		return ErrT{T: t, Lower: 0, Upper: 1}
	}
	return nil
}

func CheckTs(ts []float64) (int, error) {
	for i, t := range ts {
		if err := CheckT(t); err != nil {
			return i, err
		}
	}
	return len(ts), nil
}

func CheckProfile(p Profile) error {
	if p.Valid() {
		return nil
	}
	return ErrUnknownProfile(p)
}

func Verify(p Profile, ts []float64) error {
	if err := CheckProfile(p); err != nil {
		return err
	}
	_, err := CheckTs(ts)
	return err
}
