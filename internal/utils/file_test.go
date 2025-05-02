package utils

import (
	"os"
	"testing"
)

func TestFileExists(t *testing.T) {
	fname := "testfile.tmp"
	os.WriteFile(fname, []byte("data"), 0644)
	defer os.Remove(fname)

	if !FileExists(fname) {
		t.Errorf("file should exist")
	}

	if FileExists("nonexistentfile.tmp") {
		t.Errorf("file shouldn't exist")
	}
}
