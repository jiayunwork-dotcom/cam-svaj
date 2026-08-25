package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"cam-svaj/internal/cam"
	"cam-svaj/internal/kin"
)

func decodeRequest(r *http.Request) (SVAJRequest, error) {
	var req SVAJRequest
	if r.Body == nil {
		return req, errors.New("request body is empty")
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return req, fmt.Errorf("read request body: %w", err)
	}
	if len(body) == 0 {
		return req, errors.New("request body is empty")
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return req, fmt.Errorf("malformed JSON: %w", err)
	}
	return req, nil
}

func buildSpec(req SVAJRequest) (cam.Spec, error) {
	theta := req.ThetaDeg
	if len(theta) == 0 {
		n := req.Points
		if n < 2 {
			return cam.Spec{}, errors.New(
				"theta_deg must be a non-empty array, or points must be >= 2",
			)
		}
		theta = kin.Linspace(0, cam.FullRevolutionDeg, n)
	}
	return cam.New(req.Profile, req.Lift, req.BetaDeg, req.Omega, theta)
}
