package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestHandleCSS(t *testing.T) {
	req := httptest.NewRequest("GET", "/style.css", nil)
	w := httptest.NewRecorder()

	HandleCSS(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if ct != "text/css" {
		t.Errorf("expected Content-Type 'text/css', got '%s'", ct)
	}
	body := w.Body.String()
	if len(body) < 50 {
		t.Errorf("expected CSS content, got short response: %s", body)
	}
}

func TestStartWebServer_HelpFlag(t *testing.T) {
	// Simulate CLI args: mklog webgraph --help
	os.Args = []string{"mklog", "webgraph", "--help"}

	// We don't expect panic, just output to stdout
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("unexpected panic: %v", r)
		}
	}()
	StartWebServer() // Should return early without error
}
