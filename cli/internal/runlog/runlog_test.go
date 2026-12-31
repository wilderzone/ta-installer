package runlog

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"wilderzone.org/tai/internal/config"
)

func TestOpenKeepsTheMostRecentLogs(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, config.LOGS_DIRECTORY)
	if err := os.Mkdir(directory, os.FileMode(0755)); err != nil {
		t.Fatalf("create the logs directory: %v", err)
	}
	// None of these are the utility's own logs, so they have to be left alone.
	expected := []string{"update.txt", "update-notes.txt", "verify-2020.01.01-09.00.00.txt"}
	existing := slices.Clone(expected)
	// One more run than is kept, from New Year's Eve into the new year. Their names have to sort
	// in the order they were started.
	for run := range config.MAX_LOG_FILE_COUNT + 1 {
		name := "update-" + time.Date(2020, time.December, 31, 9 + run * 6, 0, 0, 0, time.Local).Format(TIMESTAMP_FORMAT) + EXTENSION
		existing = append(existing, name)
		// The log that's about to be opened takes one of the places.
		if run >= 2 {
			expected = append(expected, name)
		}
	}
	for _, name := range existing {
		if err := os.WriteFile(filepath.Join(directory, name), nil, os.FileMode(0644)); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
	}

	log := Open(root, "update")
	log.WriteLine("this run")
	log.Close()

	contents, err := os.ReadFile(log.Path)
	if err != nil || !strings.HasSuffix(string(contents), "this run\n") {
		t.Errorf("got a log of %q (%v), want this run", contents, err)
	}
	expected = append(expected, filepath.Base(log.Path))
	slices.Sort(expected)
	kept := []string{}
	entries, _ := os.ReadDir(directory)
	for _, entry := range entries {
		kept = append(kept, entry.Name())
	}
	if !slices.Equal(kept, expected) {
		t.Errorf("kept %q, want %q", kept, expected)
	}
}

func TestALogThatCantBeCreatedIsDiscarded(t *testing.T) {
	// A file where the installation should be.
	root := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(root, nil, os.FileMode(0644)); err != nil {
		t.Fatalf("create the file: %v", err)
	}
	log := Open(root, "update")
	defer log.Close()
	if _, err := log.Write([]byte("ignored")); err != nil || log.Path != "" {
		t.Errorf("got a log at %q (%v), want one that discards what's written to it", log.Path, err)
	}
}
