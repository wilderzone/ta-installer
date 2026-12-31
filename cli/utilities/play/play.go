package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/installation"
	"wilderzone.org/tai/internal/runlog"
)

type arguments struct {
	prepare bool
	loginServer string
}

func main() {
	os.Exit(run())
}

// run does the work and returns a process exit code. It never calls os.Exit itself, so
// every path back to main goes through the same reporting.
func run() int {
	args, ignored, err := parseArguments(os.Args[1:])
	if err != nil {
		return fail(io.Discard, err)
	}

	game, _, err := installation.Locate()
	if err != nil {
		return fail(io.Discard, err)
	}

	log := runlog.Open(game, "launch")
	defer log.Close()

	// Log the arguments passed to `play`.
	fmt.Fprintf(log, "Utility arguments: loginServer=%s, prepare=%t\n", args.loginServer, args.prepare)
	if len(ignored) > 0 {
		fmt.Fprintf(log, "Ignored unrecognised arguments: %q\n", ignored)
	}

	if args.prepare {
		err = prepareRuntime(game, log)
	} else {
		if !offerUpdate(log) {
			return 1
		}
		err = playGame(game, args.loginServer, log)
	}
	if err != nil {
		return fail(log, err)
	}

	return 0
}

// parseArguments reads the launcher's arguments, and returns them along with any it doesn't
// recognise. A recognised flag with a bad value produces an error.
//
// The shortcuts that start this launcher are written by the installer, but the launcher
// itself comes from the default repository, so the two aren't always from the same release.
// A shortcut written for a newer launcher may pass it a flag it doesn't know yet, which
// shouldn't stop the game from starting.
func parseArguments(command []string) (arguments, []string, error) {
	args := arguments{}
	fs := flag.NewFlagSet("play", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // Errors are surfaced by the caller instead.
	// Set up the compatibility layer and exit, without starting the game. The installer
	// runs this at the end of an install so the first launch isn't the one that pays for
	// it. On a platform that runs the game directly this does nothing.
	fs.BoolVar(&args.prepare, "prepare", false, "")
	fs.StringVar(&args.loginServer, "hostx", config.DEFAULT_LOGIN_SERVER, "")

	ignored := []string{}
	remaining := command
	for {
		err := fs.Parse(remaining)
		// The flag package has no error of its own for an unknown flag, only this message.
		// It has already moved past the flag, so the arguments still to parse are the ones
		// after it.
		if err != nil && (strings.HasPrefix(err.Error(), "flag provided but not defined") || errors.Is(err, flag.ErrHelp)) {
			ignored = append(ignored, remaining[len(remaining) - len(fs.Args()) - 1])
			remaining = fs.Args()
		} else if err == nil && fs.NArg() > 0 {
			// Parsing stops at the first argument that isn't a flag. This launcher takes no
			// positional arguments, so it's most likely the value of an unknown flag before it,
			// and is skipped to get to any flags after it.
			ignored = append(ignored, fs.Arg(0))
			remaining = fs.Args()[1:]
		} else {
			return args, ignored, err
		}
	}
}

// playGame starts the game, with TAMods if it's installed, and waits for it to exit.
//
// The compatibility layer is set up first if it isn't yet, since TAMods' config directory is
// inside it on Linux. The installer does this at the end of an install, so the first launch
// isn't the one that pays for it, but an installation whose utilities arrived late still
// needs it done here.
func playGame(game string, loginServer string, log io.Writer) error {
	err := prepareRuntime(game, log)
	if err != nil {
		return err
	}
	applyMods(game, log)
	err = launchGame(game, loginServer, log)
	removeMods(game, log)
	return err
}

// gameArguments returns the argv the game is always started with.
//
// Nothing here is quoted. These are passed straight to the process rather than through a
// shell or a shortcut's command line, so a quote would become part of the value and the game
// would go looking for a log path that includes it.
func gameArguments(loginServer string) []string {
	return []string{
		"-hostx=" + loginServer,
	}
}

// fail reports why the game didn't start, to the launcher's log file, and to the console (if there is one).
func fail(log io.Writer, err error) int {
	fmt.Fprintln(os.Stderr, err.Error())
	fmt.Fprintln(log, err.Error())
	return 1
}
