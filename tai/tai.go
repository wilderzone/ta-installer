package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"wilderzone.org/tai/internal/console"
)

func main() {
	arguments, err := getArguments()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		usage(os.Stderr)
		os.Exit(1)
	}

	err = validateArguments(&arguments)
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

	// Commands that can run for a long time take a context, so they can be stopped part-way through.
	ctx, cancel := cancellation()
	defer cancel()

	switch arguments.method {
		case "asset":
			err = GenerateAssetFile(console, arguments)

		case "manifest":
			err = GenerateManifestFile(console, arguments)

		case "check":
			err = Check(console, arguments)

		case "check-repo":
			err = CheckRepo(ctx, console, arguments)

		case "check-updates":
			err = CheckUpdates(ctx, console, arguments)

		case "install":
			err = Install(ctx, console, arguments)

		case "list":
			err = List(ctx, console, arguments)

		case "uninstall":
			err = Uninstall(ctx, console, arguments)

		case "update":
			err = Update(ctx, console, arguments)

		case "verify":
			err = Verify(ctx, console, arguments)

		case "version":
			err = Version(ctx, console, arguments)
	}

	// A cancelled run is reported rather than failed: it stopped at a safe point and logs
	// how to resume. The exit code is still non-zero, so a caller - the bundled uninstaller,
	// which deletes the installation directory afterwards - can't mistake it for a successfully
	// completed run.
	if errors.Is(err, context.Canceled) {
		console.Log(interruption(arguments.method))
		os.Exit(1)
	}

	if err != nil {
		console.Fail(err)
		os.Exit(1)
	}
}
