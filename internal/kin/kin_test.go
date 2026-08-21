package kin

import (
	"math"
	"testing"
)

func TestParabolicMidpointContinuity(t *testing.T) {
	left := Eval(Parabolic, 0.5-1e-12)
	right := Eval(Parabolic, 0.5+1e-12)
	if math.Abs(left.S-right.S) > 1e-9 {
		t.Errorf("parabolic displacement discontinuous at midpoint: left %v vs right %v", left.S, right.S)
	}
	if math.Abs(left.V-right.V) > 1e-9 {
		t.Errorf("parabolic velocity discontinuous at midpoint: left %v vs right %v", left.V, right.V)
	}
	if left.A <= 0 {
		t.Errorf("parabolic acceleration at left of midpoint should be positive, got %v", left.A)
	}
	if right.A >= 0 {
		t.Errorf("parabolic acceleration at right of midpoint should be negative, got %v", right.A)
	}
}

func TestCycloidEndpointAccelZero(t *testing.T) {
	start := Eval(Cycloid, 0)
	end := Eval(Cycloid, 1)
	if math.Abs(start.A) > 1e-12 {
		t.Errorf("cycloid acceleration at T=0 should be 0, got %v", start.A)
	}
	if math.Abs(end.A) > 1e-12 {
		t.Errorf("cycloid acceleration at T=1 should be 0, got %v", end.A)
	}
	if math.Abs(start.V) > 1e-12 {
		t.Errorf("cycloid velocity at T=0 should be 0, got %v", start.V)
	}
	if math.Abs(end.V) > 1e-12 {
		t.Errorf("cycloid velocity at T=1 should be 0, got %v", end.V)
	}
}

func TestCosineEndpointVelocityZero(t *testing.T) {
	start := Eval(Cosine, 0)
	end := Eval(Cosine, 1)
	if math.Abs(start.V) > 1e-12 {
		t.Errorf("cosine velocity at T=0 should be 0, got %v", start.V)
	}
	if math.Abs(end.V) > 1e-12 {
		t.Errorf("cosine velocity at T=1 should be 0, got %v", end.V)
	}
	if start.A == 0 {
		t.Errorf("cosine acceleration at T=0 should be nonzero, got %v", start.A)
	}
	if end.A == 0 {
		t.Errorf("cosine acceleration at T=1 should be nonzero, got %v", end.A)
	}
}

func TestProfilesReachUnitLift(t *testing.T) {
	profiles := []Profile{Parabolic, Cycloid, Cosine}
	for _, p := range profiles {
		got := Eval(p, 1).S
		want := 1.0
		if math.Abs(got-want) > 1e-12 {
			t.Errorf("%v dimensionless displacement at T=1: got %v, want %v", p, got, want)
		}
		gotStart := Eval(p, 0).S
		if math.Abs(gotStart) > 1e-12 {
			t.Errorf("%v dimensionless displacement at T=0: got %v, want 0", p, gotStart)
		}
	}
}

func TestParabolicEndpointAccelNonzero(t *testing.T) {
	start := Eval(Parabolic, 0)
	end := Eval(Parabolic, 1)
	if start.A != 4 {
		t.Errorf("parabolic acceleration at T=0 should be 4, got %v", start.A)
	}
	if end.A != -4 {
		t.Errorf("parabolic acceleration at T=1 should be -4, got %v", end.A)
	}
	if end.V != 0 {
		t.Errorf("parabolic velocity at T=1 should be 0, got %v", end.V)
	}
}

func TestParseProfileRejectsUnknown(t *testing.T) {
	_, err := ParseProfile("trochoid")
	if err == nil {
		t.Errorf("ParseProfile should reject unknown profile, got nil error")
	}
	want := "unknown profile"
	if len(err.Error()) < len(want) || err.Error()[:len(want)] != want {
		t.Errorf("unknown profile error message: got %q, want prefix %q", err.Error(), want)
	}
}

func TestCycloidPeakCoefficients(t *testing.T) {
	if math.Abs(CycloidPeakSlope-2.0) > 1e-12 {
		t.Errorf("cycloid peak slope coefficient: got %v, want 2", CycloidPeakSlope)
	}
	if math.Abs(CycloidPeakAccelCoeff-2*math.Pi) > 1e-12 {
		t.Errorf("cycloid peak accel coefficient: got %v, want %v", CycloidPeakAccelCoeff, 2*math.Pi)
	}
	if math.Abs(CycloidPeakJerkCoeff-4*math.Pi*math.Pi) > 1e-12 {
		t.Errorf("cycloid peak jerk coefficient: got %v, want %v", CycloidPeakJerkCoeff, 4*math.Pi*math.Pi)
	}
}
