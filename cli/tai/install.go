package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"wilderzone.org/tai/internal/assets"
	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/installation"
	"wilderzone.org/tai/internal/protocol"
)

// Handle the "install" command.
func Install(ctx context.Context, console *Console, arguments arguments) error {
	// Report anything about this machine that would stop the game running while the user
	// can still act on it, rather than after several gigabytes have been downloaded.
	if !preflight(console) && !confirm(console, arguments) {
		return userErrorf(nil, "Install cancelled.")
	}

	plan, err := planInstall(ctx, console, arguments)
	if err != nil {
		return err
	}
	if len(plan.Required) != 0 {
		console.Log(protocol.INSTALLING_DEPENDENCIES, assets.AssetNames(plan.Required))
	}

	// Warn about a lack of space while nothing has been written or downloaded yet.
	if checkFreeSpace(console, arguments.path, plan.Download, "installation") {
		if arguments.stopIfShort {
			return stoppedShort()
		}
		if !confirm(console, arguments) {
			return userErrorf(nil, "Install cancelled.")
		}
	}

	// Create the installation directory, if it doesn't already exist.
	err = os.MkdirAll(arguments.path, os.FileMode(0755))
	if err != nil {
		return userErrorf(err, "Couldn't create the target directory %s.", arguments.path)
	}

	// Clear the temp directory on the way out.
	defer clearTempDirectory(arguments.path)

	// Save the manifest before downloading any assets, so an interrupted install is still recognised.
	err = installation.WriteManifest(arguments.path, plan.Manifest)
	if err != nil {
		return userErrorf(err, "Couldn't save the manifest to %s.", arguments.path)
	}

	// The utilities come first, so that a failure here doesn't waste the much larger download.
	err = setUpUtilities(ctx, console, arguments, plan.Manifest)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	console.Log(protocol.INSTALLING)

	failed := downloadAssets(ctx, console, arguments, plan.Download, "Downloaded")
	// The remaining assets were never fetched, so there is nothing to finish setting up.
	// The manifest is already on disk, which allows `install` or `verify` to resume.
	if err := ctx.Err(); err != nil {
		return err
	}

	// Create the logs directory.
	err = os.MkdirAll(filepath.Join(arguments.path, config.LOGS_DIRECTORY), os.FileMode(0755))
	if err != nil {
		return fmt.Errorf("create logs directory: %w", err)
	}

	// Create shortcuts.
	err = createShortcuts(console, arguments.path, arguments.shortcuts)
	if err != nil {
		console.Log(protocol.SHORTCUTS_FAILURE)
		console.Detail("create shortcuts", err)
	}

	// Install prerequisites.
	prerequisitesErr := prerequisites(ctx, console, arguments)
	if err := ctx.Err(); err != nil {
		return err
	}
	if prerequisitesErr != nil {
		return userErrorOr(prerequisitesErr, "The game files were installed, but DirectX 9 couldn't be installed. The game may not start until DirectX 9 is present.")
	}

	// Recalculate the size of the installation.
	err = addUninstallerToRegistry(arguments.path, plan.Manifest.Version, true)
	console.Detail("add uninstaller to registry", err)

	reportOutcome(console, len(failed), len(plan.Download), protocol.INSTALL_SUCCESS, protocol.INSTALL_PARTIAL, protocol.INSTALL_FAILURE)
	return nil
}

// planInstall determines what to install, from what the repository has and what's already installed.
func planInstall(ctx context.Context, console *Console, arguments arguments) (assets.InstallPlan, error) {
	available, err := getManifest(ctx, console, arguments.repo)
	if err != nil {
		return assets.InstallPlan{}, userErrorf(err, "Couldn't download the game files from %s. Check your internet connection and that the repository URL is correct.", arguments.repo)
	}

	// Only trust an existing manifest if it read cleanly - a half-decoded one would
	// misreport both what is installed and how it got there.
	var installed *Manifest
	existing, err := readManifest(console, arguments.path)
	if err == nil {
		installed = &existing
	}

	plan, err := assets.PlanInstall(available, installed, arguments.include, arguments.exclude)
	var excluded *assets.ExcludedError
	switch {
		case errors.Is(err, assets.ERROR_NO_MATCH):
			return plan, userErrorf(nil, "No assets matched the given filter.")

		case errors.As(err, &excluded):
			return plan, userErrorf(nil, "Can't install %q: it requires %q, which --exclude omits. Remove %q from --exclude to continue.", excluded.Asset, excluded.Requirement, excluded.Requirement)

		case err != nil:
			return plan, userErrorf(err, "The repository at %s lists assets that can't be installed together. Please report this to the repository's maintainer.", arguments.repo)
	}
	return plan, nil
}
