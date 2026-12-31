package clean

import (
	"os"
	"path/filepath"
	"testing"
)

// The verb "open" does the same without asking the person.
func TestStartWaitsAndTellsHowItWent(t *testing.T) {
	shell := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	done := filepath.Join(t.TempDir(), "done")
	if err := start("open", shell, `/c type nul > "`+done+`"`); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(done); err != nil {
		t.Error("it did not wait:", err)
	}
	if start("open", shell, "/c exit 3") == nil {
		t.Error("nobody hears that it went wrong")
	}
	if start("open", filepath.Join(t.TempDir(), "nothing.exe"), "") == nil {
		t.Error("nobody hears that it did not start")
	}
}
