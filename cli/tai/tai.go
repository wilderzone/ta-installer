package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"wilderzone.org/tai/internal/console"
	"wilderzone.org/tai/internal/protocol"
)

func main() {
	subcommand, arguments, err := getArguments()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		usage(os.Stderr)
		os.Exit(1)
	}

	err = validateArguments(subcommand, &arguments)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}

	console := console.New(console.Options{
		Machine:  arguments.machine,
		Progress: arguments.progress,
		Silent:   arguments.silent,
		Verbose:  arguments.verbose,
		Colour:   arguments.colour,
	})

	// This is what lets a subcommand be stopped part-way through.
	ctx, cancel := cancellation()
	defer cancel()

	err = subcommand.run(ctx, console, arguments)

	// A cancelled run is reported rather than failed: it stopped at a safe point and logs
	// how to resume. The exit code is still non-zero, so a caller - the bundled uninstaller,
	// which deletes the installation directory afterwards - can't mistake it for a successfully
	// completed run.
	if errors.Is(err, context.Canceled) {
		interrupted := subcommand.interrupted
		if interrupted.Type == "" {
			interrupted = protocol.INTERRUPTED
		}
		console.Log(interrupted)
		os.Exit(1)
	}

	if err != nil {
		console.Fail(err)
		os.Exit(1)
	}
}
