package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"wilderzone.org/tai/internal/protocol"
)

type Counter struct {
	logger   *Logger
	spinner  *Spinner
	progress *Progress
	mu       sync.Mutex
	index    int
	total    int
	label    string
}

// next advances the counter and logs a progress line. It is safe to call from
// multiple goroutines; the lock also serialises the progress output.
func (c *Counter) next(message string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.index++
	progress := protocol.PROGRESS
	progress.Index = c.index
	progress.Total = c.total
	c.spinner.update(c.status())
	c.logger.log(progress, message)
}

// status is the text shown beside the spinner while the counter's work is still
// in flight. A measured download adds how far through it is, so the line moves
// between the counter's own, much rarer, steps.
func (c *Counter) status() string {
	status := fmt.Sprintf("%s...", c.label)
	if summary := c.progress.summary(); summary != "" {
		status += " " + summary
	}
	return status
}

// done stops the counter's spinner and closes off any measured download. Call it
// once every item has been counted.
func (c *Counter) done() {
	c.progress.stop()
	c.spinner.stop()
}

type Logger struct {
	machine      bool
	// progress emits the download-progress lines that logProgress describes. They are
	// opt-in because only an interface reading the output has any use for them.
	progress     bool
	silent       bool
	verbose      bool
	// escapes records whether stdout acts on escape codes, so colour and the spinner
	// are only written where they'll show as intended. This is checked separately from stderr,
	// as either stream can be redirected without the other.
	escapes      bool
	// errorEscapes records whether stderr acts on escape codes, so colour and the spinner
	// are only written where they'll show as intended. This is checked separately from stdout,
	// as either stream can be redirected without the other.
	errorEscapes bool
	// forceColour colours the output regardless, for an interface that reads it and styles the
	// colour codes itself. The spinner still needs a real terminal to redraw in.
	forceColour  bool
	// noColour records that the NO_COLOR environment variable (https://no-color.org) is set.
	// forceColour overrides it, and the spinner runs regardless.
	noColour     bool
	// mu serialises writes to stdout, so spinner frames are never interleaved
	// with log lines. It also guards the spinner's own fields.
	mu           sync.Mutex
	spinner      *Spinner
}

// Spinner animates a single line at the bottom of the output, so the user can
// tell that a slow step (a large download, say) is still making progress
// between log lines. A nil *Spinner is a valid, inert spinner: every method
// tolerates it, so callers never need to check whether one was started.
type Spinner struct {
	logger   *Logger
	message  string
	frame    int
	once     sync.Once
	quit     chan struct{}
	finished chan struct{}
}

// interruption returns the line to log when the given subcommand is cancelled part-way
// through. Each one names the command to run to pick up where the cancelled one left off,
// so an interrupted run is never a dead end.
func interruption(method string) protocol.Line {
	switch method {
		case "install":
			return protocol.INSTALL_INTERRUPTED

		case "uninstall":
			return protocol.UNINSTALL_INTERRUPTED

		case "update":
			return protocol.UPDATE_INTERRUPTED

		case "verify":
			return protocol.VERIFY_INTERRUPTED
	}
	return protocol.INTERRUPTED
}

const (
	RESET      = "\x1b[0m"
	GREY       = "\x1b[2m"
	GREEN      = "\x1b[32m"
	RED        = "\x1b[31m"
	CLEAR_LINE = "\r\x1b[2K" // Return to the start of the line and erase it.
)

var SPINNER_FRAMES = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

const SPINNER_INTERVAL = 100 * time.Millisecond

// spin starts a spinner on the line below the output and returns it, so the
// caller can update its message and stop it. It returns nil - an inert spinner -
// when stdout can't redraw a line in place (it isn't a terminal, or it's one that
// would print the escape codes as text), or in machine and silent modes, where
// redrawing would only corrupt the output.
func (l *Logger) spin(message string) *Spinner {
	if l.machine || l.silent || !l.escapes {
		return nil
	}
	l.stopSpinner() // Only one spinner can own the line at a time.
	spinner := &Spinner{
		logger:   l,
		message:  message,
		quit:     make(chan struct{}),
		finished: make(chan struct{}),
	}
	l.mu.Lock()
	l.spinner = spinner
	l.mu.Unlock()
	go spinner.run()
	return spinner
}

// run advances the animation until the spinner is stopped.
func (s *Spinner) run() {
	defer close(s.finished)
	ticker := time.NewTicker(SPINNER_INTERVAL)
	defer ticker.Stop()
	for {
		select {
			case <-s.quit:
				return

			case <-ticker.C:
				s.logger.mu.Lock()
				s.frame++
				s.draw()
				s.logger.mu.Unlock()
		}
	}
}

// draw writes the current frame over whatever is on the spinner's line. The
// caller must hold the logger's lock.
func (s *Spinner) draw() {
	text := SPINNER_FRAMES[s.frame % len(SPINNER_FRAMES)]
	text += " "
	if s.message != "" {
		text += s.message
	}
	fmt.Print(CLEAR_LINE + s.logger.colour(text, GREY))
}

// update changes the text shown beside the spinner.
func (s *Spinner) update(message string) {
	if s == nil {
		return
	}
	s.logger.mu.Lock()
	defer s.logger.mu.Unlock()
	s.message = message
}

// stop halts the animation and erases the spinner's line, leaving the cursor
// ready for ordinary output. It is safe to call more than once.
func (s *Spinner) stop() {
	if s == nil {
		return
	}
	s.once.Do(func() {
		close(s.quit)
		<-s.finished // Wait for the last frame, so nothing is drawn after the wipe.
		s.logger.mu.Lock()
		defer s.logger.mu.Unlock()
		if s.logger.spinner == s {
			s.logger.spinner = nil
		}
		fmt.Print(CLEAR_LINE)
	})
}

// stopSpinner halts whichever spinner is currently running, if any. Used before
// output that the spinner must not fight over, such as a prompt.
func (l *Logger) stopSpinner() {
	l.mu.Lock()
	spinner := l.spinner
	l.mu.Unlock()
	spinner.stop()
}

// useColour reports whether to colour a stream, given whether it acts on escape codes.
func (l *Logger) useColour(escapes bool) bool {
	if l.machine {
		return false
	}
	return l.forceColour || (escapes && !l.noColour)
}

func (l *Logger) colour(message string, colour string) string {
	if !l.useColour(l.escapes) {
		return message
	}
	return colour + message + RESET
}

func (l *Logger) errorColour(message string, colour string) string {
	if !l.useColour(l.errorEscapes) {
		return message
	}
	return colour + message + RESET
}

// count returns a progress counter for `total` items. `label` names the work in
// progress (e.g. "Downloading"), and is shown beside the spinner that runs
// between progress lines. The caller must call done() when the work finishes.
func (l *Logger) count(total int, label string) *Counter {
	counter := &Counter{logger: l, index: 0, total: total, label: label}
	counter.spinner = l.spin(counter.status())
	return counter
}

func (l *Logger) error(message ...any) {
	fmt.Fprintln(os.Stderr, message...)
}

// detail surfaces an otherwise-swallowed error on stderr, but only in verbose (-v) mode.
// The regular codepaths deliberately hide these (eg, a failed best-effort step) so this
// is the escape hatch when debugging, without cluttering normal output. A nil error is
// tolerated, so a best-effort call can be wrapped directly at the point it's ignored:
//
//	logger.detail("add uninstaller to registry", addUninstallerToRegistry(path))
func (l *Logger) detail(context string, err error) {
	if err == nil || !l.verbose {
		return
	}
	l.stopSpinner() // Keep the diagnostic line from fighting the spinner.
	l.error(l.errorColour(context + ": " + err.Error(), GREY))
}

// fail renders a top-level error for the user. It is the single place where
// errors are turned into user-facing output. Errors always go to stderr, keeping
// stdout clean for data and progress logs.
func (l *Logger) fail(err error) {
	l.stopSpinner()

	if l.machine {
		// Structured error line on stderr, so it never corrupts stdout data.
		line := protocol.ERROR
		line.Message = err.Error()
		json.NewEncoder(os.Stderr).Encode(line)
		return
	}

	var userError *UserError
	if errors.As(err, &userError) {
		l.error(l.errorColour(userError.Message, RED))
	} else {
		l.error(l.errorColour("Something went wrong: ", RED) + err.Error())
	}

	// In verbose mode, reveal the technical cause that the friendly message hides.
	if l.verbose {
		if cause := errors.Unwrap(err); cause != nil {
			l.error(l.errorColour("cause: " + cause.Error(), GREY))
		}
	}
}

func (l *Logger) log(message protocol.Line, additional ...any) {
	if l.silent {
		return
	}

	// In machine mode, and for certain message types, retain only the additional data.
	if l.machine && (message.Type == protocol.VERSION_GAME.Type || message.Type == protocol.VERSION_INSTALLER.Type) {
		message.Message = fmt.Sprint(additional...)
	} else {
		message.Message = strings.TrimSpace(message.Message + " " + fmt.Sprint(additional...))
	}

	// Hold the lock across the write so a spinner frame can't land mid-line, and
	// wipe the spinner first so it isn't left behind in the scrollback.
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.spinner != nil {
		fmt.Print(CLEAR_LINE)
	}

	if l.machine {
		encoder := json.NewEncoder(os.Stdout)
		err := encoder.Encode(message)
		if err != nil {
			l.error(err.Error())
		}
	} else {
		if message.Type == protocol.PROGRESS.Type {
			counter := l.colour(fmt.Sprintf("[%d/%d] ", message.Index, message.Total), GREY)
			message.Message = counter + message.Message
		}
		fmt.Println(message.Message)
	}

	// Redraw immediately, so the spinner reappears beneath the new line instead
	// of leaving a gap until the next tick.
	if l.spinner != nil {
		l.spinner.draw()
	}
}

// event writes a line as JSON for an interface to act on, alongside any readable lines that have
// already been written.
//
// Only the value is sent, and only under -p, not -m where log already writes all lines as JSON.
func (l *Logger) event(message protocol.Line, value ...any) {
	if !l.progress || l.machine {
		return
	}
	message.Message = strings.TrimSpace(fmt.Sprint(value...))
	l.logProgress(message)
}

// logProgress writes a line describing a download in flight. Unlike the ordinary log
// lines, this one is always JSON, in every mode: it is emitted several times a second for
// an interface to read, and a person watching a terminal is shown the spinner instead.
func (l *Logger) logProgress(message protocol.Line) {
	if l.silent {
		return
	}

	// Hold the lock across the write for the same reason log does, and wipe the spinner
	// first in case one is running alongside the reports.
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.spinner != nil {
		fmt.Print(CLEAR_LINE)
	}

	encoder := json.NewEncoder(os.Stdout)
	err := encoder.Encode(message)
	if err != nil {
		l.error(err.Error())
	}

	if l.spinner != nil {
		l.spinner.draw()
	}
}

func (l *Logger) plural(count int, singular string, plural string) string {
	if count == 1 {
		return singular
	}
	return plural
}

func (l *Logger) prompt(message protocol.Line) bool {
	l.stopSpinner() // The spinner would otherwise redraw over what the user types.

	line := ""
	if l.machine {
		line = message.Type
	} else {
		line = message.Message
	}
	fmt.Print(line)
	action := "n"
	_, _ = fmt.Scanln(&action)
	match, _ := regexp.MatchString("^[yY]", action)
	return match
}
