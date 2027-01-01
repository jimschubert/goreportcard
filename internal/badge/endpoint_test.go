package badge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/jimschubert/goreportcard/internal/check"
)

func TestEndpointJSON(t *testing.T) {
	tests := []struct {
		name   string
		result check.ChecksResult
		want   map[string]any
	}{
		{
			name:   "passing grade",
			result: check.ChecksResult{Grade: check.GradeAPlus},
			want:   map[string]any{"schemaVersion": float64(1), "label": "go report", "message": "A+", "color": "brightgreen"},
		},
		{
			name:   "check error",
			result: check.ChecksResult{Grade: check.GradeAPlus, DidError: true},
			want:   map[string]any{"schemaVersion": float64(1), "label": "go report", "message": "error", "color": "lightgrey", "isError": true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := EndpointJSON(tt.result)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for key, want := range tt.want {
				if got[key] != want {
					t.Errorf("%s = %v, want %v", key, got[key], want)
				}
			}
		})
	}
}

func TestWriteCreatesParentDirectories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "badge.json")
	if err := Write(path, check.ChecksResult{Grade: check.GradeA}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}
