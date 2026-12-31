// Package runlog keeps a log of each run of the installation utilities.
package runlog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"wilderzone.org/tai/internal/config"
)

const EXTENSION = ".txt"

// Logs are named for when their run started, in a format that sorts them from oldest to newest.
const TIMESTAMP_FORMAT = "2006.01.02-15.04.05"

// Log is the log of a single run. It's safe to write to from multiple goroutines.
type Log struct {
	// Empty if the log couldn't be created. Nothing about a run depends on its log, so
	// whatever is written to it is discarded instead.
	Path string
	mu   sync.Mutex
	file *os.File
}

// Open starts a log for the named utility in the installation at root. It also removes the
// utility's old logs, except the MAX_LOG_FILE_COUNT most recent.
func Open(root string, name string) *Log {
	directory := filepath.Join(root, config.LOGS_DIRECTORY)
	log := Create(filepath.Join(directory, name + "-" + time.Now().Format(TIMESTAMP_FORMAT) + EXTENSION))
	if log.file == nil {
		return log
	}

	removed, err := removeOld(directory, name)
	if err != nil {
		log.WriteLine(fmt.Sprintf("Failed to remove old log files: %s", err))
	}
	if len(removed) != 0 {
		log.WriteLine("Removed old log files:\n\t" + strings.Join(removed, "\n\t"))
	}
	return log
}

// Create starts a log at the given path, replacing any that's already there.
func Create(path string) *Log {
	if os.MkdirAll(filepath.Dir(path), os.FileMode(0755)) != nil {
		return &Log{}
	}
	file, err := os.Create(path)
	if err != nil {
		return &Log{}
	}
	log := &Log{Path: path, file: file}
	log.WriteLine(time.Now().Format(time.RFC1123))
	return log
}

func (l *Log) Write(p []byte) (int, error) {
	if l.file == nil {
		return len(p), nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.file.Write(p)
}

// WriteLine adds a line to the log, unless it's empty.
func (l *Log) WriteLine(text string) {
	if text != "" {
		fmt.Fprintln(l, text)
	}
}

// Close finishes the log, so the file is complete before anything opens it.
func (l *Log) Close() {
	if l.file != nil {
		_ = l.file.Close()
	}
}

// removeOld removes the named utility's logs from the directory, except the MAX_LOG_FILE_COUNT
// most recent, and returns the names of those it removed.
func removeOld(directory string, name string) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	logs := []string{}
	for _, entry := range entries {
		if !entry.IsDir() && isLog(entry.Name(), name) {
			logs = append(logs, entry.Name())
		}
	}

	// Directory entries are sorted by name, so the oldest logs are first.
	old := logs[:max(0, len(logs) - config.MAX_LOG_FILE_COUNT)]
	for index, log := range old {
		err := os.Remove(filepath.Join(directory, log))
		if err != nil {
			return old[:index], err
		}
	}
	return old, nil
}

// isLog reports whether a file is one of the named utility's logs.
func isLog(file string, name string) bool {
	timestamp, prefixed := strings.CutPrefix(file, name + "-")
	timestamp, suffixed := strings.CutSuffix(timestamp, EXTENSION)
	_, err := time.Parse(TIMESTAMP_FORMAT, timestamp)
	return prefixed && suffixed && err == nil
}
