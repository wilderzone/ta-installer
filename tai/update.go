package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"wilderzone.org/tai/internal/assets"
	"wilderzone.org/tai/internal/installation"
	"wilderzone.org/tai/internal/protocol"
)

// Handle the "update" command.
func Update(ctx context.Context, console *Console, arguments arguments) error {
	installed, available, err := findUpdate(ctx, console, arguments)
	if err != nil {
		return err
	}

	// Patching stages its downloads through the temp directory, so clear it on the way out
	// regardless of the return condition - including when the run is interrupted mid-download.
	defer clearTempDirectory(arguments.path)

	// It's already up to date, and findUpdate has said so.
	if installed.Version >= available.Version {
		return nil
	}
	manifest, err := assets.PlanUpdate(available, installed)
	if err != nil {
		return userErrorf(err, "The repository at %s lists assets that can't be installed together. Please report this to the repository's maintainer.", arguments.repo)
	}

	// Find what needs patching before saving the new manifest, so an update that stops here
	// - interrupted, or turned down for lack of space - is still found by the next `update`.
	console.Log(protocol.CHECKING_ASSETS)
	patch := checkAssets(ctx, console, arguments.path, manifest, "Needs patching")
	// Unchecked assets may need patching as well, so the update isn't complete.
	if err := ctx.Err(); err != nil {
		return err
	}
	if checkFreeSpace(console, arguments.path, patch, "the update") {
		if arguments.stopIfShort {
			return stoppedShort()
		}
		if !confirm(console, arguments) {
			return userErrorf(nil, "Update cancelled.")
		}
	}

	// Save the new manifest, and then patch the local assets.
	err = installation.WriteManifest(arguments.path, manifest)
	if err != nil {
		return userErrorf(err, "Couldn't save the updated manifest to %s.", arguments.path)
	}

	// Update the uninstaller's Registry entry with the new version number and date.
	err = addUninstallerToRegistry(arguments.path, manifest.Version, true)
	console.Detail("add uninstaller to registry", err)

	if len(patch) == 0 {
		console.Log(protocol.UPDATE_SUCCESS)
		return nil
	}

	console.Log(protocol.PATCHING_ASSETS)
	failed := downloadAssets(ctx, console, arguments, patch, "Patched")
	if err := ctx.Err(); err != nil {
		return err
	}

	// Update the uninstaller's Registry entry with the new installation size.
	err = addUninstallerToRegistry(arguments.path, manifest.Version, true)
	console.Detail("add uninstaller to registry", err)

	reportOutcome(console, len(failed), len(patch), protocol.UPDATE_SUCCESS, protocol.UPDATE_PARTIAL, protocol.UPDATE_FAILURE)
	return nil
}

// findUpdate compares the version that's installed with the one in the repository, and logs
// whether it's out of date. It returns the manifests of both.
func findUpdate(ctx context.Context, console *Console, arguments arguments) (installed Manifest, available Manifest, err error) {
	console.Log(protocol.CHECKING_FOR_UPDATES)

	installed, err = readManifest(console, arguments.path)
	if errors.Is(err, fs.ErrNotExist) {
		return installed, available, userErrorf(err, "No installation found at %s. Run `install` first.", arguments.path)
	}
	if err != nil {
		return installed, available, userErrorf(err, "The installation's manifest at %s couldn't be read.", arguments.path)
	}
	available, err = getManifest(ctx, console, arguments.repo)
	if err != nil {
		return installed, available, userErrorf(err, "Couldn't check for updates from %s. Check your connection and that the repository URL is correct.", arguments.repo)
	}

	old := fmt.Sprintf("v%d", installed.Version)
	new := fmt.Sprintf("v%d", available.Version)
	if installed.Version >= available.Version {
		console.Log(protocol.INSTALL_UP_TO_DATE, "Installation is up to date: " + console.Green(old))
	} else {
		console.Log(protocol.UPDATE_FOUND, fmt.Sprintf("%s → %s\n", console.Red(old), console.Green(new)))
	}
	return installed, available, nil
}
