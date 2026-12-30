package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/protocol"
)

func downloadInstallationUtilities(ctx context.Context, console *Console, arguments arguments) error {
	// Check if the installation utilities already exist.
	if !packageIsMissing(arguments.path, config.INSTALLATION_UTILITIES) {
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

// setUpUtilities downloads the installation utilities and registers the uninstaller.
func setUpUtilities(ctx context.Context, console *Console, arguments arguments, manifest Manifest) error {
	err := downloadInstallationUtilities(ctx, console, arguments)
	if err != nil {
		return userErrorf(err, "Couldn't download the installation utilities, which are needed to run the game. Check your internet connection, then try again.")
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
	return nil
}

// verifyUtilities checks the installed utilities (tai-cli.exe and friends) against the checksums
// published on the official CDN, and repairs them if the user agrees. It returns an error if they're
// left damaged or missing. Without a network they can't be checked, but as long as they're all
// there, that's reported and swallowed rather than failing verify.
func verifyUtilities(ctx context.Context, console *Console, arguments arguments, manifest Manifest) error {
	damaged := checkPackage(ctx, console, arguments.path, config.INSTALLATION_UTILITIES, config.UTILITIES_CHECKSUMS_SOURCE, protocol.UTILITIES_CHECK_SKIPPED, protocol.UTILITIES_VERIFIED, protocol.UTILITIES_DAMAGED)
	if len(damaged) != 0 {
		if !confirm(console, arguments) {
			return userErrorf(nil, "The installation utilities weren't repaired. Run `verify` again to repair them.")
		}
		err := repairUtilities(ctx, console, arguments.path, damaged, manifest)
		if err != nil {
			return userErrorf(err, "The installation utilities couldn't be repaired. Run `verify` again to retry.")
		}
	}

	// A cancelled run reports the interruption itself; there may be nothing wrong with them.
	if ctx.Err() == nil && packageIsMissing(arguments.path, config.INSTALLATION_UTILITIES) {
		return userErrorf(nil, "Some of the installation utilities are missing, and couldn't be restored. Check your internet connection, then run `verify` again.")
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
