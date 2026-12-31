package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"wilderzone.org/tai/internal/config"
)

func TestStartProcessPassesTheArguments(t *testing.T) {
	cmd := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	// The exit code only comes back if the arguments arrived intact.
	process, err := startProcess(cmd, []string{cmd, "/c", "exit", "3"}, t.TempDir(), "Wilderzone.TribesAscend.Test", false)
	if err != nil {
		t.Fatalf("start process: %v", err)
	}
	state, err := process.Wait()
	if err != nil {
		t.Fatalf("wait for process: %v", err)
	}
	if state.ExitCode() != 3 {
		t.Errorf("got exit code %d, want 3", state.ExitCode())
	}
}

func TestTheGameCantBePinnedWithoutAShortcut(t *testing.T) {
	// A test isn't started from a shortcut, so there's no ID to pass on.
	appID, pinnable := gameAppID(io.Discard)
	if appID != config.UNPINNABLE_APP_ID || pinnable {
		t.Errorf("got %q, pinnable=%t; want %q, not pinnable", appID, pinnable, config.UNPINNABLE_APP_ID)
	}
}
