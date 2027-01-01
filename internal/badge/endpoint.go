package badge

import (
	"encoding/json"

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
