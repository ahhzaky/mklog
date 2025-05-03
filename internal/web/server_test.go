package web

import (
	"os"
	"testing"
)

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
