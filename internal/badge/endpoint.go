package badge

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/jimschubert/goreportcard/internal/check"
)

// EndpointJSON returns a shields.io endpoint badge for the check result.
func EndpointJSON(result check.ChecksResult) ([]byte, error) {
	payload := struct {
		SchemaVersion int    `json:"schemaVersion"`
		Label         string `json:"label"`
		Message       string `json:"message"`
		Color         string `json:"color"`
		IsError       bool   `json:"isError,omitempty"`
	}{
		SchemaVersion: 1,
		Label:         "go report",
		Message:       string(result.Grade),
		Color:         colorForGrade(result.Grade),
	}
	if result.DidError {
		payload.Message = "error"
		payload.Color = "lightgrey"
		payload.IsError = true
	}
	return json.Marshal(payload)
}

// Write writes a shields.io endpoint badge, creating parent directories as needed.
func Write(path string, result check.ChecksResult) error {
	data, err := EndpointJSON(result)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
