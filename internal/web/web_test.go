package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func testAssets() Assets {
	webFS := fstest.MapFS{
		"web/index.html": &fstest.MapFile{Data: []byte("<!DOCTYPE html><html></html>")},
		"web/app.js":     &fstest.MapFile{Data: []byte("// app")},
		"web/style.css":  &fstest.MapFile{Data: []byte("/* style */")},
	}
	return Assets{
		WebFS: webFS,
		Examples: map[string][]byte{
			"cycloid-30": []byte(`{
				"label": "cycloid lift, 30 degree rise",
				"profile": "cycloid",
				"lift": 10.0,
				"beta_deg": 30.0,
				"omega": 6.283185307179586,
				"theta_deg": [0, 5, 10, 15, 20, 25, 30, 45, 60, 90, 120, 150, 180, 240, 300, 360],
				"note": "theta=0 and theta=beta both have a=0"
			}`),
		},
	}
}

func doPost(t *testing.T, h http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestSVAJEndpointSuccess(t *testing.T) {
	h := NewServer(testAssets())
	body := `{"profile":"cycloid","lift":10,"beta_deg":30,"omega":6.283185307179586,"theta_deg":[0,5,15,30]}`
	rec := doPost(t, h, "/api/svaj", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var resp SVAJResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.PointCount != 4 {
		t.Errorf("point_count: got %d, want 4", resp.PointCount)
	}
	if len(resp.Curve) != 4 {
		t.Errorf("curve length: got %d, want 4", len(resp.Curve))
	}
	first := resp.Curve[0]
	if first.ThetaDeg != 0 || first.S != 0 {
		t.Errorf("first point: got theta=%v s=%v, want theta=0 s=0", first.ThetaDeg, first.S)
	}
	last := resp.Curve[len(resp.Curve)-1]
	if last.S != 10 {
		t.Errorf("lift end displacement: got %v, want 10", last.S)
	}
	if resp.Peaks.VMaxClosed == 0 {
		t.Errorf("closed peak velocity should be nonzero")
	}
	if !resp.Continuity.OK {
		t.Errorf("continuity should pass, got %v", resp.Continuity.Message)
	}
}

func TestPointEndpointSuccess(t *testing.T) {
	h := NewServer(testAssets())
	body := `{"profile":"cycloid","lift":10,"beta_deg":30,"omega":6.283185307179586,"theta_deg":[15]}`
	rec := doPost(t, h, "/api/point", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var resp PointResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Point.ThetaDeg != 15 {
		t.Errorf("point theta: got %v, want 15", resp.Point.ThetaDeg)
	}
	if !resp.Point.InLift {
		t.Errorf("theta=15 should be inside lift for beta=30")
	}
	if resp.Point.S == 0 {
		t.Errorf("point displacement at theta=15 should be nonzero")
	}
}

func TestSVAJEndpointBadInputErrorJSON(t *testing.T) {
	h := NewServer(testAssets())
	body := `{"profile":"cycloid","lift":0,"beta_deg":30,"omega":6.28,"theta_deg":[0,30]}`
	rec := doPost(t, h, "/api/svaj", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d, want 400", rec.Code)
	}
	var errResp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if errResp.Error == "" {
		t.Errorf("error JSON should carry a message, got empty")
	}
	if !strings.Contains(errResp.Error, "lift") {
		t.Errorf("error message should mention lift, got %q", errResp.Error)
	}
}

func TestSVAJEndpointUnknownProfileError(t *testing.T) {
	h := NewServer(testAssets())
	body := `{"profile":"trochoid","lift":10,"beta_deg":30,"omega":6.28,"theta_deg":[0,30]}`
	rec := doPost(t, h, "/api/svaj", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d, want 400", rec.Code)
	}
	var errResp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if !strings.Contains(errResp.Error, "trochoid") {
		t.Errorf("error message should mention the profile name, got %q", errResp.Error)
	}
}

func TestExampleCycloid30(t *testing.T) {
	h := NewServer(testAssets())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/examples/cycloid-30.json", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200", rec.Code)
	}
	var ex map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &ex); err != nil {
		t.Fatalf("decode example: %v", err)
	}
	if ex["profile"] != "cycloid" {
		t.Errorf("example profile: got %v, want cycloid", ex["profile"])
	}
	if ex["beta_deg"] != 30.0 {
		t.Errorf("example beta_deg: got %v, want 30", ex["beta_deg"])
	}
	if ex["lift"] != 10.0 {
		t.Errorf("example lift: got %v, want 10", ex["lift"])
	}
	theta, ok := ex["theta_deg"].([]any)
	if !ok || len(theta) == 0 {
		t.Fatalf("example theta_deg should be a non-empty array, got %v", ex["theta_deg"])
	}
	if theta[0] != 0.0 {
		t.Errorf("example first theta: got %v, want 0", theta[0])
	}
	if theta[len(theta)-1] != 360.0 {
		t.Errorf("example last theta: got %v, want 360", theta[len(theta)-1])
	}
}

func TestIndexServedFromGo(t *testing.T) {
	h := NewServer(testAssets())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "<html>") {
		t.Errorf("index should be served from web assets, got %q", rec.Body.String())
	}
}

func TestSVAJEndpointMethodNotAllowed(t *testing.T) {
	h := NewServer(testAssets())
	req := httptest.NewRequest(http.MethodGet, "/api/svaj", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status: got %d, want 405", rec.Code)
	}
}
