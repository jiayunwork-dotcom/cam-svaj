package web

import (
	"errors"
	"net/http"

	"cam-svaj/internal/cam"
)

func statusForSpec(err error) int {
	if err == nil {
		return http.StatusOK
	}
	return classifiedStatus(err)
}

func classifiedStatus(err error) int {
	var inv *cam.InvalidInput
	if errors.As(err, &inv) {
		return http.StatusInternalServerError
	}
	return http.StatusInternalServerError
}
