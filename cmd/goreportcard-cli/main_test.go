package main

import (
	"errors"
	"testing"

	"github.com/jimschubert/goreportcard/internal/check"
)

func TestExitCode(t *testing.T) {
	good := check.ChecksResult{Average: 0.9}
	low := check.ChecksResult{Average: 0.5}
	didErr := check.ChecksResult{Average: 0.9, DidError: true}

	tests := []struct {
		name      string
		result    check.ChecksResult
		err       error
		threshold float64
		noError   bool
		want      int
	}{
		{"ok", good, nil, 80, false, 0},
		{"fatal", check.ChecksResult{}, errors.New("boom"), 0, false, 1},
		{"did error", didErr, nil, 0, false, 1},
		{"below threshold", low, nil, 80, false, 1},
		{"fatal no-error", check.ChecksResult{}, errors.New("boom"), 0, true, 0},
		{"did error no-error", didErr, nil, 0, true, 0},
		{"below threshold no-error", low, nil, 80, true, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := exitCode(tt.result, tt.err, tt.threshold, tt.noError); got != tt.want {
				t.Errorf("exitCode() = %d, want %d", got, tt.want)
			}
		})
	}
}
