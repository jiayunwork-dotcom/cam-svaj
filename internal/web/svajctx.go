package web

import (
	"context"

	"cam-svaj/internal/cam"
)

func abortIfCancelled() error {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx.Err()
}

func evalSVAJWithCancel(spec cam.Spec) (cam.Report, error) {
	if err := abortIfCancelled(); err != nil {
		return cam.Report{}, err
	}
	return spec.Compute(), nil
}
