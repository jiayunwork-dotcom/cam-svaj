package cam

import (
	"math"
	"testing"

	"cam-svaj/internal/kin"
)

func grid() []float64 {
	return kin.Linspace(0, FullRevolutionDeg, 721)
}

func cycloidSpec(lift, beta float64) Spec {
	spec, err := New("cycloid", lift, beta, 2*math.Pi, grid())
	if err != nil {
		panic(err)
	}
	return spec
}

func TestValidateRejectsInvalidSpec(t *testing.T) {
	bad := []struct {
		name    string
		profile string
		lift    float64
		beta    float64
		omega   float64
		theta   []float64
	}{
		{"zero lift", "cycloid", 0, 30, 6, grid()},
		{"negative lift", "cycloid", -1, 30, 6, grid()},
		{"zero beta", "cycloid", 10, 0, 6, grid()},
		{"negative beta", "cycloid", 10, -30, 6, grid()},
		{"full circle beta", "cycloid", 10, 360, 6, grid()},
		{"zero omega", "cycloid", 10, 30, 0, grid()},
		{"unknown profile", "trochoid", 10, 30, 6, grid()},
		{"empty grid", "cycloid", 10, 30, 6, nil},
		{"out of range theta", "cycloid", 10, 30, 6, []float64{-5}},
	}
	for _, c := range bad {
		_, err := New(c.profile, c.lift, c.beta, c.omega, c.theta)
		if err == nil {
			t.Errorf("%s: New should reject invalid spec, got nil error", c.name)
		}
	}
}

func TestLiftEndReachesH(t *testing.T) {
	for _, profile := range []string{"cycloid", "cosine", "parabolic"} {
		spec, err := New(profile, 10, 30, 2*math.Pi, []float64{0, 30})
		if err != nil {
			t.Fatalf("%s: New failed: %v", profile, err)
		}
		rep := spec.Compute()
		got := rep.Points[len(rep.Points)-1].S
		want := 10.0
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: lift end displacement: got %v, want %v", profile, got, want)
		}
		if !rep.Continuity.LiftEndSOK {
			t.Errorf("%s: lift end displacement check should pass", profile)
		}
	}
}

func TestDoubleHScalesLinearly(t *testing.T) {
	base := cycloidSpec(10, 30)
	doubled := base.ScaleLiftSpec(2)
	repBase := base.Compute()
	repDouble := doubled.Compute()
	if len(repBase.Points) != len(repDouble.Points) {
		t.Fatalf("point counts differ: base %d vs doubled %d", len(repBase.Points), len(repDouble.Points))
	}
	for i := range repBase.Points {
		b := repBase.Points[i]
		d := repDouble.Points[i]
		if math.Abs(d.S-2*b.S) > 1e-9 {
			t.Errorf("theta=%v s scaling: got %v, want 2x base %v", b.ThetaDeg, d.S, b.S)
		}
		if math.Abs(d.V-2*b.V) > 1e-9 {
			t.Errorf("theta=%v v scaling: got %v, want 2x base %v", b.ThetaDeg, d.V, b.V)
		}
		if math.Abs(d.A-2*b.A) > 1e-9 {
			t.Errorf("theta=%v a scaling: got %v, want 2x base %v", b.ThetaDeg, d.A, b.A)
		}
		if math.Abs(d.J-2*b.J) > 1e-9 {
			t.Errorf("theta=%v j scaling: got %v, want 2x base %v", b.ThetaDeg, d.J, b.J)
		}
	}
}

func TestDoubleBetaHalvesPeakSpeed(t *testing.T) {
	base := cycloidSpec(10, 30)
	doubled := base.ScaleBetaSpec(2)
	got := PeakVelocityRatio(doubled, base)
	want := 0.5
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("peak velocity after doubling beta: got ratio %v, want %v", got, want)
	}
	if math.Abs(base.HalfSpeedTheta()-15) > 1e-9 {
		t.Errorf("peak velocity theta of base: got %v, want 15", base.HalfSpeedTheta())
	}
}

func TestDwellHoldsLift(t *testing.T) {
	spec, err := New("cosine", 10, 30, 2*math.Pi, []float64{45, 120, 300})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	pts := spec.CurvePoints()
	for _, p := range pts {
		if p.InLift {
			t.Errorf("theta=%v should be in dwell, got in_lift=true", p.ThetaDeg)
		}
		if math.Abs(p.S-10) > 1e-9 {
			t.Errorf("theta=%v dwell displacement: got %v, want 10", p.ThetaDeg, p.S)
		}
		if p.V != 0 || p.A != 0 || p.J != 0 {
			t.Errorf("theta=%v dwell should be stationary, got v=%v a=%v j=%v", p.ThetaDeg, p.V, p.A, p.J)
		}
	}
}

func TestPeaksMatchClosedForm(t *testing.T) {
	spec := cycloidSpec(10, 30)
	peaks := spec.Peaks()
	betaRad := DegToRad(30)
	k := spec.Omega / betaRad
	wantV := 2 * spec.Lift * k
	wantA := 2 * math.Pi * spec.Lift * k * k
	wantJ := 4 * math.Pi * math.Pi * spec.Lift * k * k * k
	if math.Abs(peaks.VMaxClosed-wantV) > 1e-9 {
		t.Errorf("cycloid v_max closed: got %v, want %v", peaks.VMaxClosed, wantV)
	}
	if math.Abs(peaks.AMaxClosed-wantA) > 1e-9 {
		t.Errorf("cycloid a_max closed: got %v, want %v", peaks.AMaxClosed, wantA)
	}
	if math.Abs(peaks.JMaxClosed-wantJ) > 1e-9 {
		t.Errorf("cycloid j_max closed: got %v, want %v", peaks.JMaxClosed, wantJ)
	}
	if math.Abs(peaks.VMaxGrid-wantV) > 1e-6 {
		t.Errorf("cycloid v_max grid: got %v, want %v", peaks.VMaxGrid, wantV)
	}
}

func TestPointMatchesCurve(t *testing.T) {
	spec, err := New("cycloid", 10, 30, 2*math.Pi, []float64{0, 7.5, 15, 30})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	pts := spec.CurvePoints()
	for _, want := range pts {
		got := spec.PointAt(want.ThetaDeg)
		if math.Abs(got.S-want.S) > 1e-12 {
			t.Errorf("theta=%v single point s: got %v, want %v", want.ThetaDeg, got.S, want.S)
		}
		if math.Abs(got.V-want.V) > 1e-12 {
			t.Errorf("theta=%v single point v: got %v, want %v", want.ThetaDeg, got.V, want.V)
		}
		if math.Abs(got.A-want.A) > 1e-12 {
			t.Errorf("theta=%v single point a: got %v, want %v", want.ThetaDeg, got.A, want.A)
		}
	}
}

func TestParabolicFullLiftEndsAtH(t *testing.T) {
	spec, err := New("parabolic", 10, 30, 2*math.Pi, grid())
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	pts := spec.CurvePoints()

	last := pts[len(pts)-1]
	if math.Abs(last.S-10) > 1e-9 {
		t.Errorf("parabolic full rise end displacement: got %v, want 10", last.S)
	}
	if math.Abs(last.V) > 1e-9 {
		t.Errorf("parabolic velocity at lift end should be 0, got %v", last.V)
	}

	midTheta := spec.BetaDeg / 2
	var midV, maxV, nextV float64
	seen := false
	for i := range pts {
		if !pts[i].InLift {
			continue
		}
		if math.Abs(pts[i].ThetaDeg-midTheta) < 1e-9 {
			midV = pts[i].V
			seen = true
		}
		if pts[i].V > maxV {
			maxV = pts[i].V
		}
		if pts[i].ThetaDeg > midTheta {
			if nextV == 0 && pts[i].V > 0 {
				nextV = pts[i].V
			}
		}
	}
	if !seen {
		t.Fatalf("midpoint theta=%v not present in grid", midTheta)
	}
	if math.Abs(maxV-midV) > 1e-9 {
		t.Errorf("parabolic peak velocity should occur at midpoint, maxV=%v midV=%v", maxV, midV)
	}
	if nextV > midV {
		t.Errorf("parabolic velocity after midpoint should not exceed midpoint value: midV=%v nextV=%v", midV, nextV)
	}

	for i := 1; i < len(pts); i++ {
		if !pts[i].InLift || !pts[i-1].InLift {
			continue
		}
		if pts[i].ThetaDeg > midTheta && pts[i-1].ThetaDeg > midTheta {
			if pts[i].V > pts[i-1].V+1e-12 {
				t.Errorf("parabolic velocity should keep decreasing in decel half, at theta=%v got %v after %v", pts[i].ThetaDeg, pts[i].V, pts[i-1].V)
			}
		}
	}
}

func TestStartDisplacementZero(t *testing.T) {
	for _, profile := range []string{"parabolic", "cycloid", "cosine"} {
		spec, err := New(profile, 10, 30, 2*math.Pi, []float64{0, 30})
		if err != nil {
			t.Fatalf("%s: New failed: %v", profile, err)
		}
		pts := spec.CurvePoints()
		if math.Abs(pts[0].S) > 1e-9 {
			t.Errorf("%s: start displacement: got %v, want 0", profile, pts[0].S)
		}
	}
}
