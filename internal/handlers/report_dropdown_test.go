package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dgraph-io/badger/v2"
	"github.com/jimschubert/goreportcard/internal/assets"
)

func TestReportBadgeDropdown(t *testing.T) {
	db, err := badger.Open(badger.DefaultOptions("").WithInMemory(true).WithLogger(nil))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	tests := []struct {
		name   string
		domain string
		want   bool
	}{
		{name: "disabled without domain"},
		{name: "enabled with domain", domain: "reports.example.com", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := GRCHandler{AssetsFS: http.FS(assets.FS), Domain: tt.domain}
			w := httptest.NewRecorder()
			gh.ReportHandler(w, httptest.NewRequest(http.MethodGet, "/report/github.com/example/repo", nil), db, "github.com/example/repo")
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", w.Code)
			}
			body := w.Body.String()
			if !strings.Contains(body, `src="/badge/{{repo}}"`) {
				t.Error("badge image missing")
			}
			for _, content := range []string{
				`id="template-badgedropdown"`,
				`class="badge is-clickable"`,
				`$(".badge-col .badge").on("click"`,
				`https://reports.example.com/badge/`,
				`https://reports.example.com/report/`,
			} {
				if got := strings.Contains(body, content); got != tt.want {
					t.Errorf("presence of %q = %t, want %t", content, got, tt.want)
				}
			}
		})
	}
}
