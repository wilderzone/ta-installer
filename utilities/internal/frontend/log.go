package frontend

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"wilderzone.org/tai/internal/config"
)

const LOG_FILE_EXTENSION = ".txt"
const LOG_TIMESTAMP_FORMAT = "2006.01.02-15.04.05"
const MAX_LOG_FILE_COUNT = 3

// runLog keeps a readable record of a run, for the result dialog's details button. It is replaced on each run.
type runLog struct {
	// Empty if the log couldn't be created, in which case there are no details to show.
	path   string
	mu     sync.Mutex
	writer io.Writer
	file   *os.File
}

// openLog creates the log for a run of the utility. A log that can't be created discards
// what is written to it instead: nothing about a run depends on its log.
func openLog(found Installation, utility Utility) *runLog {
	timestamp := time.Now().Format(LOG_TIMESTAMP_FORMAT)
	fileName := fmt.Sprintf("%s-%s%s", utility.Command, timestamp, LOG_FILE_EXTENSION)
	path := filepath.Join(found.Game, config.LOGS_DIRECTORY, fileName)
	// A log kept open inside the installation would hinder uninstallation.
	if utility.TemporaryLog {
		path = filepath.Join(os.TempDir(), "tai-" + utility.Command + LOG_FILE_EXTENSION)
	}
	if os.MkdirAll(filepath.Dir(path), os.FileMode(0755)) != nil {
		return &runLog{writer: io.Discard}
	}
	file, err := os.Create(path)
	if err != nil {
		return &runLog{writer: io.Discard}
	}

	fmt.Fprintf(file, "%s\n", time.Now().Format(time.RFC1123))

	return &runLog{path: path, writer: file, file: file}
}

// write adds a line to the log. It is safe to call from multiple goroutines, so the CLI's
// standard output and standard error can be recorded as they arrive.
func (l *runLog) write(text string) {
	if text == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	fmt.Fprintln(l.writer, text)
}

// close finishes the log, so the file is complete before anything opens it.
func (l *runLog) close() {
	if l.file != nil {
		_ = l.file.Close()
	}
}

// removeOldLogs removes all old log files from this utility, except the MAX_LOG_FILE_COUNT most recent files.
func removeOldLogs(installation Installation, utility Utility) ([]string, error) {
	found := []string{}
	removed := []string{}

	path := filepath.Join(installation.Game, config.LOGS_DIRECTORY)
	f := os.DirFS(path)
	err := fs.WalkDir(f, ".", func(_ string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		entryName := strings.ToLower(entry.Name())
		if !entry.IsDir() && isLogFile(entryName, utility) {
			found = append(found, entryName)
		}

		return nil
	})

	if err != nil {
		return removed, err
	}

	slices.Reverse(found)
	for index, name := range found {
		if index < MAX_LOG_FILE_COUNT {
			continue
		}
		err := os.Remove(filepath.Join(path, name))
		if err != nil {
			return removed, err
		}
		removed = append(removed, name)
	}

	return removed, nil
}

// isLogFile reports whether a file is one of this utility's logs.
func isLogFile(name string, utility Utility) bool {
	timestamp, prefixed := strings.CutPrefix(name, utility.Command + "-")
	timestamp, suffixed := strings.CutSuffix(timestamp, LOG_FILE_EXTENSION)
	_, err := time.Parse(LOG_TIMESTAMP_FORMAT, timestamp)
	return prefixed && suffixed && err == nil
}
