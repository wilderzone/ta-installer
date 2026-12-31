// Package console writes the CLI's output, and asks its questions.
package console

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"

	"wilderzone.org/tai/internal/protocol"
)

const (
	RESET      = "\x1b[0m"
	GREY       = "\x1b[2m"
	GREEN      = "\x1b[32m"
	RED        = "\x1b[31m"
	CLEAR_LINE = "\r\x1b[2K" // Return to the start of the line and erase it.
)

// Console is what the CLI writes its output to: a person at a terminal, or a program that reads it.
type Console struct {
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
	forceColour  bool
	// noColour records that the NO_COLOR environment variable (https://no-color.org) is set.
	// forceColour overrides it, and the spinner runs regardless.
	noColour     bool
	// mu serialises writes to stdout, so spinner frames are never interleaved
	// with log lines. It also guards the spinner's own fields.
	mu           sync.Mutex
	spinner      *Spinner
}

// Options are how the user, or the program that's running the CLI, wants its output.
type Options struct {
	// Write each line as JSON.
	Machine  bool
	// Also report the progress of downloads, as JSON.
	Progress bool
	// Write nothing at all.
	Silent   bool
	// Include the details of errors that are otherwise hidden.
	Verbose  bool
	// Colour the output regardless, for an interface that reads it and styles the colour codes
	// itself. The spinner still needs a real terminal to redraw in.
	Colour   bool
}

func New(options Options) *Console {
	// Each stream's support for escape codes is checked once, up front, as on Windows checking
	// also switches it on.
	return &Console{
		machine:      options.Machine,
		progress:     options.Progress,
		silent:       options.Silent,
		verbose:      options.Verbose,
		escapes:      supportsEscapes(os.Stdout),
		errorEscapes: supportsEscapes(os.Stderr),
		forceColour:  options.Colour,
		noColour:     os.Getenv("NO_COLOR") != "",
	}
}

// useColour reports whether to colour a stream, given whether it acts on escape codes.
func (c *Console) useColour(escapes bool) bool {
	if c.machine {
		return false
	}
	return c.forceColour || (escapes && !c.noColour)
}

func (c *Console) colour(message string, colour string) string {
	if !c.useColour(c.escapes) {
		return message
	}
	return colour + message + RESET
}

func (c *Console) errorColour(message string, colour string) string {
	if !c.useColour(c.errorEscapes) {
		return message
	}
	return colour + message + RESET
}

func (c *Console) Green(message string) string {
	return c.colour(message, GREEN)
}

func (c *Console) Red(message string) string {
	return c.colour(message, RED)
}

func (c *Console) Grey(message string) string {
	return c.colour(message, GREY)
}

func (c *Console) error(message ...any) {
	fmt.Fprintln(os.Stderr, message...)
}

// Detail surfaces an otherwise-swallowed error on stderr, but only in verbose (-v) mode.
// The regular codepaths deliberately hide these (eg, a failed best-effort step) so this
// is the escape hatch when debugging, without cluttering normal output. A nil error is
// tolerated, so a best-effort call can be wrapped directly at the point it's ignored:
//
//	console.Detail("add uninstaller to registry", addUninstallerToRegistry(path))
func (c *Console) Detail(context string, err error) {
	if err == nil || !c.verbose {
		return
	}
	c.stopSpinner() // Keep the diagnostic line from fighting the spinner.
	c.error(c.errorColour(context + ": " + err.Error(), GREY))
}

// Fail renders a top-level error for the user. It is the single place where
// errors are turned into user-facing output. Errors always go to stderr, keeping
// stdout clean for data and progress logs.
func (c *Console) Fail(err error) {
	c.stopSpinner()

	var userError *UserError
	if c.machine {
		// Structured error line on stderr, so it never corrupts stdout data.
		line := protocol.ERROR
		line.Message = err.Error()
		json.NewEncoder(os.Stderr).Encode(line)
	} else if errors.As(err, &userError) {
		c.error(c.errorColour(userError.Message, RED))
	} else {
		c.error(c.errorColour("Something went wrong: ", RED) + err.Error())
	}

	// In verbose mode, reveal the technical cause that the friendly message hides.
	if c.verbose {
		if cause := errors.Unwrap(err); cause != nil {
			c.error(c.errorColour("cause: " + cause.Error(), GREY))
		}
	}
}

// Log writes a line, with any details added to the end of its message.
func (c *Console) Log(message protocol.Line, additional ...any) {
	if c.silent {
		return
	}

	// In machine mode, and for certain message types, retain only the additional data.
	if c.machine && (message.Type == protocol.VERSION_GAME.Type || message.Type == protocol.VERSION_INSTALLER.Type) {
		message.Message = fmt.Sprint(additional...)
	} else {
		message.Message = strings.TrimSpace(message.Message + " " + fmt.Sprint(additional...))
	}

	// Hold the lock across the write so a spinner frame can't land mid-line, and
	// wipe the spinner first so it isn't left behind in the scrollback.
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.spinner != nil {
		fmt.Print(CLEAR_LINE)
	}

	if c.machine {
		encoder := json.NewEncoder(os.Stdout)
		err := encoder.Encode(message)
		if err != nil {
			c.error(err.Error())
		}
	} else {
		if message.Type == protocol.PROGRESS.Type {
			counter := c.colour(fmt.Sprintf("[%d/%d] ", message.Index, message.Total), GREY)
			message.Message = counter + message.Message
		}
		fmt.Println(message.Message)
	}

	// Redraw immediately, so the spinner reappears beneath the new line instead
	// of leaving a gap until the next tick.
	if c.spinner != nil {
		c.spinner.draw()
	}
}

// Event writes a line as JSON for an interface to act on, alongside any readable lines that have
// already been written.
//
// Only the value is sent, and only under -p, not -m where Log already writes all lines as JSON.
func (c *Console) Event(message protocol.Line, value ...any) {
	if !c.progress || c.machine {
		return
	}
	message.Message = strings.TrimSpace(fmt.Sprint(value...))
	c.logProgress(message)
}

// Report writes a line as Log does, and then again as an Event, for an interface that needs to
// know what the line says as well as show it.
func (c *Console) Report(message protocol.Line, additional ...any) {
	c.Log(message, additional...)
	c.Event(message, message.Message + " " + fmt.Sprint(additional...))
}

// logProgress writes a line describing a download in flight. Unlike the ordinary log
// lines, this one is always JSON, in every mode: it is emitted several times a second for
// an interface to read, and a person watching a terminal is shown the spinner instead.
func (c *Console) logProgress(message protocol.Line) {
	if c.silent {
		return
	}

	// Hold the lock across the write for the same reason Log does, and wipe the spinner
	// first in case one is running alongside the reports.
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.spinner != nil {
		fmt.Print(CLEAR_LINE)
	}

	encoder := json.NewEncoder(os.Stdout)
	err := encoder.Encode(message)
	if err != nil {
		c.error(err.Error())
	}

	if c.spinner != nil {
		c.spinner.draw()
	}
}

// Prompt asks a yes-or-no question, and reports whether the answer was yes.
func (c *Console) Prompt(message protocol.Line) bool {
	c.stopSpinner() // The spinner would otherwise redraw over what the user types.

	line := ""
	if c.machine {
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
