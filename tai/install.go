package main

import (
	"context"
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
	preflightSuccessful := preflight(console)
	if !preflightSuccessful {
		proceed := arguments.yes || console.Prompt(protocol.PROMPT_PROCEED)
		if !proceed {
			return userErrorf(nil, "Install cancelled.")
		}
	}

	manifest, err := getManifest(ctx, console, arguments.repo)
	if err != nil {
		return userErrorf(err, "Couldn't download the game files from %s. Check your internet connection and that the repository URL is correct.", arguments.repo)
	}

	// Determine the filtered subset of assets.
	explicit := assets.FilterAssets(manifest.Assets, arguments.include, arguments.exclude)
	if len(explicit) == 0 {
		return userErrorf(nil, "No assets matched the given filter.")
	}

	// Pull in the dependencies of those assets.
	closure, err := assets.ResolveDependencies(manifest.Assets, explicit)
	if err != nil {
		return userErrorf(err, "The repository at %s lists assets that can't be installed together. Please report this to the repository's maintainer.", arguments.repo)
	}
	required := assets.DifferenceByName(closure, explicit)

	// `--include` only under-specifies the selection, so missing dependencies are added
	// to it. `--exclude` is the user explicitly ruling an asset out, so silently
	// installing it anyway would be wrong.
	for _, asset := range required {
		if assets.MatchesTerms(asset, arguments.exclude) {
			return userErrorf(nil, "Can't install %q: it requires %q, which --exclude omits. Remove %q from --exclude to continue.", assets.DependentOf(closure, asset.Name), asset.Name, asset.Name)
		}
	}
	if len(required) != 0 {
		console.Log(protocol.INSTALLING_DEPENDENCIES, assets.AssetNames(required))
	}

	// Only trust an existing manifest if it read cleanly - a half-decoded one would
	// misreport both what is installed and how it got there.
	existing, existErr := readManifest(console, arguments.path)
	installed := []Asset{}
	if existErr == nil {
		installed = existing.Assets
	}

	// Download the selected assets, plus any dependency that isn't installed yet. An
	// already-installed dependency is left alone - reinstalling it could mean
	// re-downloading the entire game just to add a small asset, and repairing a damaged
	// asset is `verify`'s job.
	requested := make(map[string]bool, len(explicit))
	for _, asset := range explicit {
		requested[asset.Name] = true
	}
	present := make(map[string]bool, len(installed))
	for _, asset := range installed {
		present[asset.Name] = true
	}
	subset := []Asset{}
	for _, asset := range closure {
		if requested[asset.Name] || !present[asset.Name] {
			subset = append(subset, asset)
		}
	}

	// Warn about a lack of space while nothing has been written or downloaded yet.
	if checkFreeSpace(console, arguments.path, subset, "installation") {
		if arguments.stopIfShort {
			return stoppedShort()
		}
		proceed := arguments.yes || console.Prompt(protocol.PROMPT_PROCEED)
		if !proceed {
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

	// Merge with any existing installation so repeated installs are additive.
	// Keep the existing (older) version so a later `update` still reconciles every
	// asset; a fresh install adopts the remote version.
	if existErr == nil {
		manifest.Assets = assets.MergeAssets(installed, closure)
		manifest.Version = min(existing.Version, manifest.Version)
	} else {
		manifest.Assets = closure
	}
	manifest.Assets = assets.ApplyAutomatic(manifest.Assets, explicit, installed)

	// Persist the manifest before downloading, so an interrupted install is still recognised.
	err = installation.WriteManifest(arguments.path, manifest)
	if err != nil {
		return userErrorf(err, "Couldn't save the manifest to %s.", arguments.path)
	}

	// Download the installation utilities.
	utilitiesErr := downloadInstallationUtilities(ctx, console, arguments)
	// Stop before reporting a cancelled download as a broken utilities package, and
	// before registering an uninstaller for an installation that doesn't exist yet.
	if err := ctx.Err(); err != nil {
		return err
	}
	if utilitiesErr != nil {
		// Installation utilities are non-essential, so shouldn't throw an actual error.
		console.Log(protocol.UTILITIES_FAILURE)
		console.Detail("download installation utilities", utilitiesErr)
	} else {
		// Create a shortcut in the root directory for convenience.
		err := createUninstallShortcut(arguments.path)
		console.Detail("create uninstall shortcut", err)
		// Add the uninstall utility to the Registry so the game can be uninstalled through Windows.
		err = addUninstallerToRegistry(arguments.path, manifest.Version, true)
		console.Detail("add uninstaller to registry", err)
		if err != nil {
			console.Log(protocol.UTILITIES_FAILURE)
		}
	}

	console.Log(protocol.INSTALLING)

	failed := downloadAssets(ctx, console, arguments, subset, "Downloaded")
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
	if utilitiesErr == nil {
		err := addUninstallerToRegistry(arguments.path, manifest.Version, true)
		console.Detail("add uninstaller to registry", err)
	}

	if len(failed) == len(subset) {
		console.Report(protocol.INSTALL_FAILURE)
	} else if len(failed) != 0 {
		console.Report(protocol.INSTALL_PARTIAL)
	} else {
		console.Log(protocol.INSTALL_SUCCESS)
	}

	return nil
}
