package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"wilderzone.org/tai/internal/protocol"
)

// Handle the "check" command.
func Check(ctx context.Context, console *Console, arguments arguments) error {
	// Report the free space as well, so an interface choosing where to install can warn
	// about a lack of it before anything starts.
	reportFreeSpace(console, arguments.path)

	_, err := readManifest(console, arguments.path)
	if errors.Is(err, fs.ErrNotExist) {
		// No manifest means no installation. This is an expected outcome.
		console.Log(protocol.INSTALL_NOT_FOUND)
		return nil
	}
	if err != nil {
		// The manifest exists but couldn't be read. Reported as a line of
		// its own as well, so an interface can tell it apart from any other error.
		console.Log(protocol.MANIFEST_UNREADABLE, fmt.Sprintf("Found an installation at %s, but its manifest couldn't be read.", arguments.path))
		return userErrorf(err, "Couldn't identify the installation's files.")
	}

	console.Log(protocol.INSTALL_FOUND)
	return nil
}

// Handle the "check-repo" command.
func CheckRepo(ctx context.Context, console *Console, arguments arguments) error {
	_, err := getManifest(ctx, console, arguments.repo)
	if err != nil {
		// An abandoned request says nothing about whether the repository is there.
		if err := ctx.Err(); err != nil {
			return err
		}
		console.Log(protocol.REPO_NOT_FOUND)
		return nil
	}

	console.Log(protocol.REPO_FOUND)
	return nil
}

// Handle the "check-updates" command.
func CheckUpdates(ctx context.Context, console *Console, arguments arguments) error {
	_, _, err := findUpdate(ctx, console, arguments)
	return err
}
