package frontend

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"wilderzone.org/tai/internal/config"
)

// runLogName returns the name of the log of a utility's run started at the given time.
func runLogName(utility Utility, started time.Time) string {
	return utility.Command + "-" + started.Format(LOG_TIMESTAMP_FORMAT) + LOG_FILE_EXTENSION
}

func TestOpenLogStartsANewLogForEachRun(t *testing.T) {
	// Each run's log is kept apart from the others, and named for when the run started, so a
	// problem can still be found once the utility has been run again.
	found := Installation{Game: t.TempDir()}
	utility := Utility{Command: "verify"}
	logs := filepath.Join(found.Game, config.LOGS_DIRECTORY)
	err := os.MkdirAll(logs, os.FileMode(0755))
	if err != nil {
		t.Fatalf("create the logs directory: %v", err)
	}
	earlier := runLogName(utility, time.Date(2000, time.January, 1, 12, 0, 0, 0, time.Local))
	err = os.WriteFile(filepath.Join(logs, earlier), []byte("earlier run\n"), os.FileMode(0644))
	if err != nil {
		t.Fatalf("create an earlier run's log: %v", err)
	}

	started := time.Now().Truncate(time.Second)
	log := openLog(found, utility)
	log.write("this run")
	log.close()
	finished := time.Now()

	contents, err := os.ReadFile(filepath.Join(logs, earlier))
	if err != nil || string(contents) != "earlier run\n" {
		t.Errorf("the earlier run's log was changed: %q (%v)", contents, err)
	}

	if filepath.Dir(log.path) != logs {
		t.Fatalf("got a log at %s, want one in %s", log.path, logs)
	}
	name := filepath.Base(log.path)
	timestamp, prefixed := strings.CutPrefix(name, utility.Command + "-")
	timestamp, suffixed := strings.CutSuffix(timestamp, LOG_FILE_EXTENSION)
	when, err := time.ParseInLocation(LOG_TIMESTAMP_FORMAT, timestamp, time.Local)
	if !prefixed || !suffixed || err != nil {
		t.Fatalf("got a log named %q, want %s-<timestamp>%s", name, utility.Command, LOG_FILE_EXTENSION)
	}
	if when.Before(started) || when.After(finished) {
		t.Errorf("the log is named for %s, want the time of the run", when)
	}

	contents, err = os.ReadFile(log.path)
	if err != nil {
		t.Fatalf("read this run's log: %v", err)
	}
	if !strings.Contains(string(contents), "this run") {
		t.Errorf("the log is missing the run that wrote it: %q", contents)
	}
}

// installationWithLogs creates an installation whose logs directory holds the given files.
func installationWithLogs(t *testing.T, files ...string) Installation {
	game := t.TempDir()
	logs := filepath.Join(game, config.LOGS_DIRECTORY)
	err := os.MkdirAll(logs, os.FileMode(0755))
	if err != nil {
		t.Fatalf("create the logs directory: %v", err)
	}
	for _, file := range files {
		err := os.WriteFile(filepath.Join(logs, file), []byte{}, os.FileMode(0644))
		if err != nil {
			t.Fatalf("create %s: %v", file, err)
		}
	}
	return Installation{Game: game}
}

// remainingLogs returns the names of the files left in an installation's logs directory.
func remainingLogs(t *testing.T, found Installation) []string {
	entries, err := os.ReadDir(filepath.Join(found.Game, config.LOGS_DIRECTORY))
	if err != nil {
		t.Fatalf("read the logs directory: %v", err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestRemoveOldLogsKeepsTheMostRecent(t *testing.T) {
	// Two more runs than are kept, every four hours from the morning of New Year's Eve into the
	// new year. Logs are ordered by their names alone, which are only in the order the runs
	// started if the year comes first and the hour is on a 24-hour clock.
	utility := Utility{Command: "update"}
	logs := []string{}
	for run := range config.MAX_LOG_FILE_COUNT + 2 {
		logs = append(logs, runLogName(utility, time.Date(2025, time.December, 31, 9 + run * 4, 0, 0, 0, time.Local)))
	}
	found := installationWithLogs(t, logs...)

	removed, err := removeOldLogs(found, utility)
	if err != nil {
		t.Fatalf("remove old logs: %v", err)
	}

	old := logs[:2]
	recent := logs[2:]
	slices.Sort(removed)
	if !slices.Equal(removed, old) {
		t.Errorf("removed %q, want %q", removed, old)
	}
	kept := remainingLogs(t, found)
	if !slices.Equal(kept, recent) {
		t.Errorf("kept %q, want the %d most recent: %q", kept, config.MAX_LOG_FILE_COUNT, recent)
	}
}

func TestRemoveOldLogsLeavesOtherFilesAlone(t *testing.T) {
	// The logs directory is shared with the other utilities and the launcher, and may still
	// hold this utility's logs from before they were named for their runs. None of these are
	// this utility's to remove, nor do they count towards the logs it keeps.
	utility := Utility{Command: "update"}
	others := []string{
		"update.txt",                     // This utility's log before logs were named for their runs.
		"verify-2026.01.01-09.00.00.txt", // Another utility's log.
		"launch-2026.01.01-09.00.00.txt", // The launcher's log.
		"update-notes.txt",               // Something else entirely.
	}
	runs := []string{}
	for run := range config.MAX_LOG_FILE_COUNT + 1 {
		runs = append(runs, runLogName(utility, time.Date(2026, time.January, 1 + run, 9, 0, 0, 0, time.Local)))
	}
	found := installationWithLogs(t, slices.Concat(others, runs)...)

	removed, err := removeOldLogs(found, utility)
	if err != nil {
		t.Fatalf("remove old logs: %v", err)
	}

	if !slices.Equal(removed, runs[:1]) {
		t.Errorf("removed %q, want only the oldest run's log, %q", removed, runs[0])
	}
	kept := remainingLogs(t, found)
	for _, file := range slices.Concat(others, runs[1:]) {
		if !slices.Contains(kept, file) {
			t.Errorf("%s was removed", file)
		}
	}
}
