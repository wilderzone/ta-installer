package main

import (
	"context"
	"errors"
	"io/fs"

	"wilderzone.org/tai/internal/config"
)

// Handle the "version" command.
func Version(ctx context.Context, logger *Logger, arguments arguments) error {
	logger.log(VERSION_INSTALLER, config.VERSION)

	if len(arguments.path) != 0 {
		manifest, err := readManifest(logger, arguments.path)
		if errors.Is(err, fs.ErrNotExist) {
			return userErrorf(err, "No installation found at %s.", arguments.path)
		}
		if err != nil {
			return userErrorf(err, "Failed to read the installation's version at %s.", arguments.path)
		}
		logger.log(VERSION_GAME, manifest.Version)
	}

	return nil
}
