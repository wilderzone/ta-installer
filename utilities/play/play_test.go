package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"wilderzone.org/tai/internal/config"
)

func TestUnrecognisedArgumentsAreIgnored(t *testing.T) {
	// A shortcut written for a newer launcher may pass flags this one doesn't know, which
	// mustn't stop the game from starting, nor hide the flags it does know.
	for _, test := range []struct {
		name string
		command []string
		loginServer string
		prepare bool
		ignored []string
	}{
		{"no arguments", []string{}, config.DEFAULT_LOGIN_SERVER, false, []string{}},
		{"only known flags", []string{"-hostx=ta.example.com", "-prepare"}, "ta.example.com", true, []string{}},
		{"two dashes", []string{"--hostx=ta.example.com"}, "ta.example.com", false, []string{}},
		{"unknown flag with its value", []string{"-hostx=ta.example.com", "-appid=Example"}, "ta.example.com", false, []string{"-appid=Example"}},
		{"unknown flag before a known one", []string{"-new", "-prepare"}, config.DEFAULT_LOGIN_SERVER, true, []string{"-new"}},
		{"unknown flag's value given separately", []string{"-appid", "Example", "-hostx=ta.example.com"}, "ta.example.com", false, []string{"-appid", "Example"}},
		{"known flag's value given separately", []string{"-hostx", "ta.example.com", "-new"}, "ta.example.com", false, []string{"-new"}},
		{"known flag's value that looks like a flag", []string{"-hostx", "-new"}, "-new", false, []string{}},
		{"help flags", []string{"-h", "-help", "-prepare"}, config.DEFAULT_LOGIN_SERVER, true, []string{"-h", "-help"}},
		{"stray argument", []string{"stray", "-hostx=ta.example.com"}, "ta.example.com", false, []string{"stray"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			args, ignored, err := parseArguments(test.command)
			if err != nil {
				t.Fatalf("parse %q: %v", test.command, err)
			}
			if args.loginServer != test.loginServer || args.prepare != test.prepare {
				t.Errorf("got loginServer=%q, prepare=%t; want loginServer=%q, prepare=%t", args.loginServer, args.prepare, test.loginServer, test.prepare)
			}
			if !slices.Equal(ignored, test.ignored) {
				t.Errorf("ignored %q, want %q", ignored, test.ignored)
			}
		})
	}
}

func TestKnownFlagsWithBadValuesAreStillErrors(t *testing.T) {
	// Ignoring these would start the game with something other than what was asked for.
	for _, command := range [][]string{
		{"-hostx"},
		{"-prepare=maybe"},
	} {
		if _, _, err := parseArguments(command); err == nil {
			t.Errorf("parse %q: got no error", command)
		}
	}
}

// launchLog returns the name of the log of a launch started at the given time.
func launchLog(started time.Time) string {
	return LAUNCHER_LOG_NAME + "-" + started.Format(LAUNCHER_LOG_TIMESTAMP_FORMAT) + "." + LAUNCHER_LOG_EXTENSION
}

func TestOpenLogStartsANewLogForEachRun(t *testing.T) {
	// Each run's log is kept apart from the others, and named for when the run started, so a
	// problem can still be found once the game has been launched again.
	game := t.TempDir()
	logs := filepath.Join(game, config.LOGS_DIRECTORY)
	err := os.MkdirAll(logs, os.FileMode(0755))
	if err != nil {
		t.Fatalf("create the logs directory: %v", err)
	}
	earlier := launchLog(time.Date(2000, time.January, 1, 12, 0, 0, 0, time.Local))
	err = os.WriteFile(filepath.Join(logs, earlier), []byte("earlier run\n"), os.FileMode(0644))
	if err != nil {
		t.Fatalf("create an earlier run's log: %v", err)
	}

	started := time.Now().Truncate(time.Second)
	log, closeLog := openLog(game)
	log.Write([]byte("this run\n"))
	closeLog()
	finished := time.Now()

	contents, err := os.ReadFile(filepath.Join(logs, earlier))
	if err != nil || string(contents) != "earlier run\n" {
		t.Errorf("the earlier run's log was changed: %q (%v)", contents, err)
	}

	entries, err := os.ReadDir(logs)
	if err != nil {
		t.Fatalf("read the logs directory: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d logs, want this run's alongside the earlier one", len(entries))
	}
	name := entries[0].Name()
	if name == earlier {
		name = entries[1].Name()
	}

	timestamp, prefixed := strings.CutPrefix(name, LAUNCHER_LOG_NAME + "-")
	timestamp, suffixed := strings.CutSuffix(timestamp, "." + LAUNCHER_LOG_EXTENSION)
	when, err := time.ParseInLocation(LAUNCHER_LOG_TIMESTAMP_FORMAT, timestamp, time.Local)
	if !prefixed || !suffixed || err != nil {
		t.Fatalf("got a log named %q, want %s-<timestamp>.%s", name, LAUNCHER_LOG_NAME, LAUNCHER_LOG_EXTENSION)
	}
	if when.Before(started) || when.After(finished) {
		t.Errorf("the log is named for %s, want the time of the run", when)
	}

	contents, err = os.ReadFile(filepath.Join(logs, name))
	if err != nil {
		t.Fatalf("read this run's log: %v", err)
	}
	if !strings.Contains(string(contents), "this run") {
		t.Errorf("the log is missing the run that wrote it: %q", contents)
	}
}

func TestOpenLogSurvivesAnUnwritableInstallation(t *testing.T) {
	// A file where the logs directory would go, so it can't be created. Nothing about a
	// launch depends on the log, so this has to be survivable rather than fatal.
	game := filepath.Join(t.TempDir(), "game")
	err := os.WriteFile(game, []byte{}, os.FileMode(0644))
	if err != nil {
		t.Fatalf("create the blocking file: %v", err)
	}

	log, closeLog := openLog(game)
	defer closeLog()
	if log == nil {
		t.Fatal("got no writer, want one that discards")
	}
	_, err = log.Write([]byte("ignored\n"))
	if err != nil {
		t.Errorf("writing to the fallback log failed: %v", err)
	}
}

// installationWithLogs creates an installation whose logs directory holds the given files, and
// returns where it is.
func installationWithLogs(t *testing.T, files ...string) string {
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
	return game
}

// remainingLogs returns the names of the files left in an installation's logs directory.
func remainingLogs(t *testing.T, game string) []string {
	entries, err := os.ReadDir(filepath.Join(game, config.LOGS_DIRECTORY))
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
	logs := []string{}
	for run := range config.MAX_LOG_FILE_COUNT + 2 {
		logs = append(logs, launchLog(time.Date(2025, time.December, 31, 9 + run * 4, 0, 0, 0, time.Local)))
	}
	game := installationWithLogs(t, logs...)

	removed, err := removeOldLogs(game)
	if err != nil {
		t.Fatalf("remove old logs: %v", err)
	}

	old := logs[:2]
	recent := logs[2:]
	slices.Sort(removed)
	if !slices.Equal(removed, old) {
		t.Errorf("removed %q, want %q", removed, old)
	}
	kept := remainingLogs(t, game)
	if !slices.Equal(kept, recent) {
		t.Errorf("kept %q, want the %d most recent: %q", kept, config.MAX_LOG_FILE_COUNT, recent)
	}
}

func TestRemoveOldLogsLeavesOtherFilesAlone(t *testing.T) {
	// The logs directory is shared with the other utilities, and may still hold the launcher's
	// logs from before they were named for their runs. None of these are the launcher's to
	// remove, nor do they count towards the logs it keeps.
	others := []string{
		"launch.txt",                     // The launcher's log before logs were named for their runs,
		"launcher.txt",                   // and before that.
		"update-2026.01.01-09.00.00.txt", // Another utility's log.
		"launch-options.txt",             // Something else entirely.
	}
	launches := []string{}
	for run := range config.MAX_LOG_FILE_COUNT + 1 {
		launches = append(launches, launchLog(time.Date(2026, time.January, 1 + run, 9, 0, 0, 0, time.Local)))
	}
	game := installationWithLogs(t, slices.Concat(others, launches)...)

	removed, err := removeOldLogs(game)
	if err != nil {
		t.Fatalf("remove old logs: %v", err)
	}

	if !slices.Equal(removed, launches[:1]) {
		t.Errorf("removed %q, want only the oldest launch's log, %q", removed, launches[0])
	}
	kept := remainingLogs(t, game)
	for _, file := range slices.Concat(others, launches[1:]) {
		if !slices.Contains(kept, file) {
			t.Errorf("%s was removed", file)
		}
	}
}
