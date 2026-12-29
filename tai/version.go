package main

import (
	"context"
	"errors"
	"io/fs"

	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/protocol"
)

// Handle the "version" command.
func Version(ctx context.Context, console *Console, arguments arguments) error {
	console.Log(protocol.VERSION_INSTALLER, config.VERSION)

	if len(arguments.path) != 0 {
		manifest, err := readManifest(console, arguments.path)
		if errors.Is(err, fs.ErrNotExist) {
			return userErrorf(err, "No installation found at %s.", arguments.path)
		}
		if err != nil {
			return userErrorf(err, "Failed to read the installation's version at %s.", arguments.path)
		}
		console.Log(protocol.VERSION_GAME, manifest.Version)
	}

	return nil
}
