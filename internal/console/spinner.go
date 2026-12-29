package console

import (
	"fmt"
	"sync"
	"time"
)

var SPINNER_FRAMES = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

const SPINNER_INTERVAL = 100 * time.Millisecond

// Spinner animates a single line at the bottom of the output, so the user can
// tell that a slow step (a large download, say) is still making progress
// between log lines. A nil *Spinner is a valid, inert spinner: every method
// tolerates it, so callers never need to check whether one was started.
type Spinner struct {
	console  *Console
	message  string
	frame    int
	once     sync.Once
	quit     chan struct{}
	finished chan struct{}
}

// Spin starts a spinner on the line below the output and returns it, so the
// caller can update its message and stop it. It returns nil - an inert spinner -
// when stdout can't redraw a line in place (it isn't a terminal, or it's one that
// would print the escape codes as text), or in machine and silent modes, where
// redrawing would only corrupt the output.
func (c *Console) Spin(message string) *Spinner {
	if c.machine || c.silent || !c.escapes {
		return nil
	}
	c.stopSpinner() // Only one spinner can own the line at a time.
	spinner := &Spinner{
		console:  c,
		message:  message,
		quit:     make(chan struct{}),
		finished: make(chan struct{}),
	}
	c.mu.Lock()
	c.spinner = spinner
	c.mu.Unlock()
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
				s.console.mu.Lock()
				s.frame++
				s.draw()
				s.console.mu.Unlock()
		}
	}
}

// draw writes the current frame over whatever is on the spinner's line. The
// caller must hold the console's lock.
func (s *Spinner) draw() {
	text := SPINNER_FRAMES[s.frame % len(SPINNER_FRAMES)]
	text += " "
	if s.message != "" {
		text += s.message
	}
	fmt.Print(CLEAR_LINE + s.console.colour(text, GREY))
}

// update changes the text shown beside the spinner.
func (s *Spinner) update(message string) {
	if s == nil {
		return
	}
	s.console.mu.Lock()
	defer s.console.mu.Unlock()
	s.message = message
}

// Stop halts the animation and erases the spinner's line, leaving the cursor
// ready for ordinary output. It is safe to call more than once.
func (s *Spinner) Stop() {
	if s == nil {
		return
	}
	s.once.Do(func() {
		close(s.quit)
		<-s.finished // Wait for the last frame, so nothing is drawn after the wipe.
		s.console.mu.Lock()
		defer s.console.mu.Unlock()
		if s.console.spinner == s {
			s.console.spinner = nil
		}
		fmt.Print(CLEAR_LINE)
	})
}

// stopSpinner halts whichever spinner is currently running, if any. Used before
// output that the spinner must not fight over, such as a prompt.
func (c *Console) stopSpinner() {
	c.mu.Lock()
	spinner := c.spinner
	c.mu.Unlock()
	spinner.Stop()
}
