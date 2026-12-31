package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dgraph-io/badger/v2"
	"github.com/jimschubert/goreportcard/internal/assets"
)

func TestHandlerConfiguration(t *testing.T) {
	db, err := badger.Open(badger.DefaultOptions("").WithInMemory(true).WithLogger(nil))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	gh := GRCHandler{
		AssetsFS:           http.FS(assets.FS),
		Domain:             "reports.example.com",
		GoogleAnalyticsKey: "test-analytics-key",
	}
	t.Run("report", func(t *testing.T) {
		w := httptest.NewRecorder()
		gh.ReportHandler(w, httptest.NewRequest(http.MethodGet, "/report/github.com/example/repo", nil), db, "github.com/example/repo")
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", w.Code)
		}
		for _, want := range []string{"reports.example.com", "test-analytics-key"} {
			if !strings.Contains(w.Body.String(), want) {
				t.Errorf("report does not contain %q", want)
			}
		}
	})
	t.Run("about", func(t *testing.T) {
		w := httptest.NewRecorder()
		gh.AboutHandler(w, httptest.NewRequest(http.MethodGet, "/about/", nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "test-analytics-key") {
			t.Fatalf("about page: status = %d, analytics key present = %t", w.Code, strings.Contains(w.Body.String(), "test-analytics-key"))
		}
	})
}
