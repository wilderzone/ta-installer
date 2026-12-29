package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"sync"

	"wilderzone.org/tai/internal/assets"
	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/format"
	"wilderzone.org/tai/internal/protocol"
)

// Handle the "verify" command.
func Verify(ctx context.Context, console *Console, arguments arguments) error {
	manifest, err := readManifest(console, arguments.path)
	if errors.Is(err, fs.ErrNotExist) {
		return userErrorf(err, "No installation found at %s to verify.", arguments.path)
	}
	if err != nil {
		return userErrorf(err, "The installation's manifest at %s couldn't be read.", arguments.path)
	}

	// Repairing a damaged asset stages the download through the temp directory, so clear it on the way
	// out regardless of the return condition - including when the run is interrupted mid-download.
	defer clearTempDirectory(arguments.path)

	damaged := checkAssets(ctx, console, arguments.path, manifest, "Damaged")
	// Assets that were never checked aren't known to be healthy, so a cancelled run
	// can't report a verdict on the installation.
	if err := ctx.Err(); err != nil {
		return err
	}
	refreshInstallDate := len(damaged) != 0

	if len(damaged) != 0 {
		message := format.Plural(len(damaged), "asset is damaged and needs", "assets are damaged and need") + " to be redownloaded. "
		console.Log(protocol.ASSETS_ARE_DAMAGED, fmt.Sprintf("%d %s", len(damaged), message))
		// Redownloading is already asked about, so a lack of space is only worth a warning before it.
		if checkFreeSpace(console, arguments.path, damaged, "the repair") && arguments.stopIfShort {
			return stoppedShort()
		}

		proceed := arguments.yes || console.Prompt(protocol.PROMPT_PROCEED)
		if !proceed {
			return userErrorf(nil, "The damaged assets weren't repaired. Run `verify` again to repair them.")
		}
		console.Log(protocol.REDOWNLOADING)
		failed := downloadAssets(ctx, console, arguments, damaged, "Downloaded")
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(failed) != 0 {
			return userErrorf(nil, "Some assets couldn't be re-downloaded. Run `verify` again to retry.")
		}
	}

	// Also verify the packages that live outside the game manifest, whose checksums are
	// fetched from the CDN: the installation utilities, and the Linux compatibility layer.
	err = verifyUtilities(ctx, console, arguments, manifest)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	// Create shortcuts and update the uninstaller's Registry entry.
	err = createUninstallShortcut(arguments.path)
	console.Detail("create uninstall shortcut", err)
	err = addUninstallerToRegistry(arguments.path, manifest.Version, refreshInstallDate)
	console.Detail("add uninstaller to registry", err)
	err = createShortcuts(console, arguments.path, arguments.shortcuts)
	if err != nil {
		console.Log(protocol.SHORTCUTS_FAILURE)
		console.Detail("create shortcuts", err)
	}

	preflight(console)

	err = verifyRuntime(ctx, console, arguments)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	console.Log(protocol.INSTALL_VERIFIED)
	return nil
}

// checkAssets verifies each asset in the manifest against what is on disk,
// logging per-asset progress, and returns the assets that need to be
// re-downloaded. `damagedLabel` is the word shown for a damaged asset
// (e.g. "Damaged" for verify, "Needs patching" for update).
func checkAssets(ctx context.Context, console *Console, root string, manifest Manifest, damagedLabel string) []Asset {
	counter := console.Count(len(manifest.Assets), "Verifying")
	defer counter.Done()
	var mu sync.Mutex
	damaged := []Asset{}

	parallel(ctx, manifest.Assets, config.VERIFY_CONCURRENCY, func(asset Asset) {
		results := assets.VerifyAsset(ctx, root, asset)
		message := asset.Name
		if ctx.Err() != nil {
			message += ": " + console.Grey("Cancelled")
		} else if len(results) == 0 {
			message += ": " + console.Green("Verified")
		} else {
			mu.Lock()
			damaged = append(damaged, asset)
			mu.Unlock()
			message += ": " + console.Red(damagedLabel) + " " + console.Grey(assets.Describe(results))
		}
		counter.Next(message)
	})

	return damaged
}
