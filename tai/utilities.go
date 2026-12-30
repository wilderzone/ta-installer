package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"wilderzone.org/tai/internal/assets"
	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/protocol"
)

func downloadInstallationUtilities(ctx context.Context, console *Console, arguments arguments) error {
	// Check if the installation utilities already exist.
	if !installationUtilitiesAreMissing(arguments) {
		return nil
	}

	// Download.
	spinner := console.Spin("")
	err := download(ctx, config.DEFAULT_REPO, arguments.path, config.INSTALLATION_UTILITIES, nil)
	spinner.Stop()
	if err != nil {
		return err
	}

	console.Log(protocol.UTILITIES_SUCCESS)
	return nil
}

// setUpUtilities downloads the installation utilities and registers the uninstaller, and returns
// whether the utilities are there. The game works without them, so a failure is only reported.
func setUpUtilities(ctx context.Context, console *Console, arguments arguments, manifest Manifest) bool {
	err := downloadInstallationUtilities(ctx, console, arguments)
	// Stop before reporting a cancelled download as a broken utilities package, and
	// before registering an uninstaller for an installation that doesn't exist yet.
	if ctx.Err() != nil {
		return false
	}
	if err != nil {
		console.Log(protocol.UTILITIES_FAILURE)
		console.Detail("download installation utilities", err)
		return false
	}

	// Create a shortcut in the root directory for convenience.
	err = createUninstallShortcut(arguments.path)
	console.Detail("create uninstall shortcut", err)
	// Add the uninstall utility to the Registry so the game can be uninstalled through Windows.
	err = addUninstallerToRegistry(arguments.path, manifest.Version, true)
	console.Detail("add uninstaller to registry", err)
	if err != nil {
		console.Log(protocol.UTILITIES_FAILURE)
	}
	return true
}

func installationUtilitiesAreMissing(arguments arguments) bool {
	for _, file := range config.INSTALLATION_UTILITIES.Files {
		path := filepath.Join(arguments.path, config.INSTALLATION_UTILITIES_DIRECTORY, file.File)
		exists := fileExists(path)
		if !exists {
			return true
		}
	}

	return false
}

// verifyUtilities checks the installed utilities (tai-cli.exe and friends) against the checksums
// published on the official CDN, and repairs them if the user agrees. It only returns an error if
// they're left damaged: the game files have already been verified by the time it runs, so a
// missing network is reported and swallowed rather than failing verify.
func verifyUtilities(ctx context.Context, console *Console, arguments arguments, manifest Manifest) error {
	// The checksums live on the CDN, not in this binary, so this needs the network. If it's
	// unavailable, the game files have still been verified - don't fail over it.
	util, err := getPublishedAsset(ctx, config.DEFAULT_REPO, config.UTILITIES_CHECKSUMS_SOURCE, config.INSTALLATION_UTILITIES)
	if err != nil {
		// A cancelled run reports the interruption itself; this wasn't skipped.
		if ctx.Err() == nil {
			console.Log(protocol.UTILITIES_CHECK_SKIPPED, err.Error())
		}
		return nil
	}

	damaged := assets.VerifyAsset(ctx, arguments.path, util)
	if ctx.Err() != nil {
		return nil
	}
	if len(damaged) == 0 {
		console.Log(protocol.UTILITIES_VERIFIED)
		return nil
	}
	console.Log(protocol.UTILITIES_DAMAGED, assets.Describe(damaged))

	proceed := arguments.yes || console.Prompt(protocol.PROMPT_PROCEED)
	if !proceed {
		return userErrorf(nil, "The installation utilities weren't repaired. Run `verify` again to repair them.")
	}
	err = repairUtilities(ctx, console, arguments.path, damaged, manifest)
	if err != nil {
		return userErrorf(err, "The installation utilities couldn't be repaired. Run `verify` again to retry.")
	}
	return nil
}

// repairUtilities re-downloads the utilities package and replaces the damaged files. A
// running executable (tai-cli.exe, or verify.exe if it launched this run) can't be
// overwritten in place, so those are handed to a batch script that replaces them once this
// process exits. When TAI runs from elsewhere (such as the GUI's temp copy) nothing under
// the Installer directory is locked and every file is replaced directly.
func repairUtilities(ctx context.Context, console *Console, root string, damaged []FileResult, manifest Manifest) error {
	// Download a fresh package into a staging directory. Nothing there is locked, so it
	// always unpacks cleanly to staging/Installer.
	staging, err := os.MkdirTemp("", "tai-utilities-*")
	if err != nil {
		return fmt.Errorf("create staging directory: %w", err)
	}
	err = download(ctx, config.DEFAULT_REPO, staging, config.INSTALLATION_UTILITIES, nil)
	if err != nil {
		_ = os.RemoveAll(staging)
		return err
	}

	source := filepath.Join(staging, config.INSTALLATION_UTILITIES_DIRECTORY)
	installer := filepath.Join(root, config.INSTALLATION_UTILITIES_DIRECTORY)
	// The directory may be gone entirely if every utility was missing.
	_ = os.MkdirAll(installer, os.FileMode(0777))
	repaired := []string{}
	locked := []string{}
	for _, result := range damaged {
		name := result.File.File
		if replaceInPlace(filepath.Join(source, name), filepath.Join(installer, name)) != nil {
			locked = append(locked, name)
		} else {
			repaired = append(repaired, name)
		}
	}

	if len(repaired) != 0 {
		console.Log(protocol.UTILITIES_REPAIRED, strings.Join(repaired, ", "))
		err := addUninstallerToRegistry(root, manifest.Version, true)
		console.Detail("add uninstaller to registry", err)
	}

	if len(locked) != 0 {
		scheduleUtilitiesReplace(staging, installer, locked)
		console.Log(protocol.UTILITIES_REPAIR_DEFERRED, strings.Join(locked, ", "))
	} else {
		_ = os.RemoveAll(staging)
	}
	return nil
}
