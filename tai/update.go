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
	console.Log(protocol.CHECKING_FOR_UPDATES)

	localManifest, err := readManifest(console, arguments.path)
	if errors.Is(err, fs.ErrNotExist) {
		return userErrorf(err, "No installation found at %s. Run `install` first.", arguments.path)
	}
	if err != nil {
		return userErrorf(err, "The installation's manifest at %s couldn't be read.", arguments.path)
	}
	remoteManifest, err := getManifest(ctx, console, arguments.repo)
	if err != nil {
		return userErrorf(err, "Couldn't check for updates from %s. Check your connection and that the repository URL is correct.", arguments.repo)
	}

	// Patching stages its downloads through the temp directory, so clear it on the way out
	// regardless of the return condition - including when the run is interrupted mid-download.
	defer clearTempDirectory(arguments.path)

	// Compare the version fields of the local and remote manifests.
	if localManifest.Version >= remoteManifest.Version {
		version := console.Green(fmt.Sprintf("v%d", localManifest.Version))
		console.Log(protocol.INSTALL_UP_TO_DATE, "Installation is up to date: " + version)
		return nil
	}
	old := console.Red(fmt.Sprintf("v%d", localManifest.Version))
	new := console.Green(fmt.Sprintf("v%d", remoteManifest.Version))
	console.Log(protocol.UPDATE_FOUND, fmt.Sprintf("%s → %s\n", old, new))

	// Restrict the update to the assets that are actually installed, so a subset
	// install is not re-expanded to the full catalogue. Resolving from there picks up
	// any dependency the new version has added, which would otherwise leave the
	// installation broken. The flags have to be re-applied because the remote manifest
	// doesn't carry them.
	installedAssets := assets.IntersectByName(remoteManifest.Assets, localManifest.Assets)
	closure, err := assets.ResolveDependencies(remoteManifest.Assets, installedAssets)
	if err != nil {
		return userErrorf(err, "The repository at %s lists assets that can't be installed together. Please report this to the repository's maintainer.", arguments.repo)
	}
	remoteManifest.Assets = assets.ApplyAutomatic(closure, assets.ExplicitAssets(localManifest.Assets), localManifest.Assets)

	// Find what needs patching before saving the new manifest, so an update that stops here
	// - interrupted, or turned down for lack of space - is still found by the next `update`.
	console.Log(protocol.CHECKING_ASSETS)
	patch := checkAssets(ctx, console, arguments.path, remoteManifest, "Needs patching")
	// Unchecked assets may need patching as well, so the update isn't complete.
	if err := ctx.Err(); err != nil {
		return err
	}
	if checkFreeSpace(console, arguments.path, patch, "the update") {
		if arguments.stopIfShort {
			return stoppedShort()
		}
		proceed := arguments.yes || console.Prompt(protocol.PROMPT_PROCEED)
		if !proceed {
			return userErrorf(nil, "Update cancelled.")
		}
	}

	// Save the new manifest, and then patch the local assets.
	err = installation.WriteManifest(arguments.path, remoteManifest)
	if err != nil {
		return userErrorf(err, "Couldn't save the updated manifest to %s.", arguments.path)
	}

	// Update the uninstaller's Registry entry with the new version number and date.
	err = addUninstallerToRegistry(arguments.path, remoteManifest.Version, true)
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
	err = addUninstallerToRegistry(arguments.path, remoteManifest.Version, true)
	console.Detail("add uninstaller to registry", err)

	if len(failed) == len(patch) {
		console.Report(protocol.UPDATE_FAILURE)
	} else if len(failed) != 0 {
		console.Report(protocol.UPDATE_PARTIAL)
	} else {
		console.Log(protocol.UPDATE_SUCCESS)
	}
	return nil
}
