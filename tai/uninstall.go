package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"wilderzone.org/tai/internal/assets"
	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/installation"
	"wilderzone.org/tai/internal/protocol"
)

// Handle the "uninstall" command.
func Uninstall(ctx context.Context, console *Console, arguments arguments) error {
	filterProvided := len(arguments.remove) != 0 || len(arguments.keep) != 0
	if arguments.removeSettings && filterProvided {
		return userErrorf(nil, "The game's settings are only removed along with the whole installation, so --remove-settings can't be combined with --remove or --keep.")
	}

	installed, err := readManifest(console, arguments.path)
	if errors.Is(err, fs.ErrNotExist) {
		// No manifest means no installation. This is an expected outcome.
		console.Log(protocol.INSTALL_NOT_FOUND)
		return nil
	}
	if err != nil {
		// The manifest is present but unreadable.
		if filterProvided {
			// A surgical uninstall needs the manifest to know which files to remove.
			return userErrorf(err, "Can't remove a subset of the installed assets: the installation's manifest at %s is unreadable.", arguments.path)
		}
		// A full uninstall can still proceed, but confirm first.
		console.Log(protocol.MANIFEST_UNREADABLE, fmt.Sprintf("The installation's manifest at %s couldn't be read.", arguments.path))
		if !arguments.yes && !console.Prompt(protocol.PROMPT_UNINSTALL_ANYWAY) {
			return nil
		}
		return removeInstallation(ctx, console, arguments.path, arguments.removeSettings)
	}

	plan, err := assets.PlanUninstall(installed.Assets, arguments.remove, arguments.keep)
	if err != nil {
		return userErrorf(nil, "No installed assets matched the provided filters. Nothing will be uninstalled.")
	}
	if len(plan.Dependents) != 0 {
		console.Log(protocol.UNINSTALL_DEPENDENTS, assets.AssetNames(plan.Dependents))
	}
	if len(plan.Orphans) != 0 {
		console.Log(protocol.UNINSTALL_ORPHANS, assets.AssetNames(plan.Orphans))
	}

	// If nothing would remain installed, remove the entire installation.
	if len(plan.Remaining) == 0 {
		if filterProvided {
			console.Log(protocol.UNINSTALL_MATCHED_ALL)
		}
		// This line is the question itself, so it's only worth printing when it will be asked.
		if !arguments.yes {
			console.Log(protocol.UNINSTALL_EVERYTHING)
		}
		if !confirm(console, arguments) {
			return userErrorf(nil, "Uninstall cancelled.")
		}
		return removeInstallation(ctx, console, arguments.path, arguments.removeSettings)
	}

	// Confirm before removing assets the filters didn't name. Orphaned dependencies
	// aren't confirmed - they were TAI's own doing, not the user's.
	if len(plan.Dependents) != 0 && !confirm(console, arguments) {
		return userErrorf(nil, "Uninstall cancelled.")
	}
	return removeAssets(ctx, console, arguments.path, installed, plan)
}

// removeAssets removes only the planned assets' files, and updates the manifest to match.
func removeAssets(ctx context.Context, console *Console, root string, installed Manifest, plan assets.UninstallPlan) error {
	console.Log(protocol.UNINSTALLING)
	survivorFiles := assetFilePaths(root, plan.Remaining)
	counter := console.Count(len(plan.Remove), "Removing")
	defer counter.Done()
	removed := []Asset{}
	prune := map[string]bool{}
	for _, asset := range plan.Remove {
		// Stop before rewriting the manifest: leaving it listing the assets that are
		// only half-removed is what lets another `uninstall` finish the job.
		if err := ctx.Err(); err != nil {
			return err
		}
		err := removeAssetFiles(root, asset, survivorFiles, prune)
		if err == nil {
			removed = append(removed, asset)
		}
		counter.Next(asset.Name + ": " + describeRemoval(console, err))
	}
	pruneEmptyDirectories(root, prune)

	// Rewrite the manifest so it reflects the assets that remain installed, including any that
	// couldn't be removed, so that another `uninstall` can try again. Keep the existing
	// version - the surviving assets are unchanged.
	remaining := assets.DifferenceByName(installed.Assets, removed)
	err := installation.WriteManifest(root, Manifest{Assets: remaining, Version: installed.Version})
	if err != nil {
		return userErrorf(err, "Removed the assets, but couldn't update the manifest at %s.", root)
	}

	// The game is still installed, so keep the uninstaller's Registry entry up to date.
	err = addUninstallerToRegistry(root, installed.Version, true)
	console.Detail("add uninstaller to registry", err)

	reportUninstall(console, len(plan.Remove) - len(removed), len(plan.Remove), root)
	return nil
}

// removeInstallation clears the entire install directory and the external
// shortcuts, and the game's settings if `includeSettings` is set. Used when no subset
// is requested, or when nothing would remain installed after a filtered uninstall.
func removeInstallation(ctx context.Context, console *Console, root string, includeSettings bool) error {
	console.Log(protocol.UNINSTALLING)

	// Remove all entries in the specified directory.
	entries, err := os.ReadDir(root)
	if err != nil {
		return userErrorf(err, "Couldn't read the installation directory %s.", root)
	}

	// When the running CLI lives inside the installation's own utilities directory - as it
	// does when launched by the bundled uninstaller - Windows won't let it delete that
	// directory, because the CLI's own image is locked. Skip it and let the external
	// uninstaller remove it once this process exits. Run from anywhere else (such as the
	// GUI's temp copy), the directory is deleted along with everything else.
	skipUtilities := runningInsideUtilities(root)
	targets := make([]os.DirEntry, 0, len(entries))
	for _, entry := range entries {
		if skipUtilities && entry.Name() == config.INSTALLATION_UTILITIES_DIRECTORY {
			continue
		}
		targets = append(targets, entry)
	}

	// Another `uninstall` needs the utilities and the manifest, so they're removed last, and only
	// if everything else has been.
	last := []string{config.INSTALLATION_UTILITIES_DIRECTORY, config.MANIFEST_NAME}
	slices.SortStableFunc(targets, func(a os.DirEntry, b os.DirEntry) int {
		return slices.Index(last, a.Name()) - slices.Index(last, b.Name())
	})

	counter := console.Count(len(targets), "Removing")
	defer counter.Done()
	removed := 0
	failed := 0
	for _, entry := range targets {
		if err := ctx.Err(); err != nil {
			return err
		}
		if failed != 0 && slices.Contains(last, entry.Name()) {
			break
		}
		err := os.RemoveAll(filepath.Join(root, entry.Name()))
		if err != nil {
			failed += 1
		} else {
			removed += 1
		}
		counter.Next(entry.Name() + ": " + describeRemoval(console, err))
	}

	// Whatever is left keeps the shortcuts and the Registry entry pointing at a
	// real installation, so those stay until the removal actually completes.
	if failed == 0 {
		// Remove the external Start Menu and Desktop shortcuts (best-effort).
		err := removeShortcuts(root)
		if err != nil {
			console.Log(protocol.SHORTCUTS_REMOVE_FAILURE)
			console.Detail("remove shortcuts", err)
		}
		if includeSettings {
			removeSettings(console)
		}
		err = removeUninstallerFromRegistry()
		console.Detail("remove uninstaller from registry", err)
	}

	reportUninstall(console, failed, removed + failed, root)
	return nil
}

// describeRemoval describes how removing something went, given the error it returned.
func describeRemoval(console *Console, err error) string {
	if err != nil {
		return console.Red("Failed") + ": " + err.Error()
	}
	return console.Green("Removed")
}

// reportUninstall sums up an uninstall, saying where any remaining files are.
func reportUninstall(console *Console, failed int, total int, root string) {
	partial := protocol.UNINSTALL_PARTIAL
	partial.Message += " " + root
	reportOutcome(console, failed, total, protocol.UNINSTALL_SUCCESS, partial, protocol.UNINSTALL_FAILURE)
}

// runningInsideUtilities reports whether the currently running executable lives directly
// inside the installation's utilities directory. When it does, the CLI can't delete that
// directory, so removeInstallation leaves it for the external uninstaller to clean up.
func runningInsideUtilities(root string) bool {
	self, err := os.Executable()
	if err != nil {
		return false
	}
	if resolved, err := filepath.EvalSymlinks(self); err == nil {
		self = resolved
	}
	utilities := filepath.Join(root, config.INSTALLATION_UTILITIES_DIRECTORY)
	if resolved, err := filepath.EvalSymlinks(utilities); err == nil {
		utilities = resolved
	}
	return samePath(filepath.Dir(self), utilities)
}

// assetFilePaths returns the set of on-disk paths for every file in the given assets.
func assetFilePaths(root string, group []Asset) map[string]bool {
	paths := map[string]bool{}
	for _, asset := range group {
		for _, file := range asset.Files {
			paths[filepath.Join(root, asset.Destination, file.File)] = true
		}
	}
	return paths
}

// removeAssetFiles deletes an asset's files from disk, skipping any path still
// owned by a surviving asset. Parent directories of removed files are recorded in
// `prune` for later empty-directory cleanup. Returns the first error encountered.
func removeAssetFiles(root string, asset Asset, keep map[string]bool, prune map[string]bool) error {
	var firstErr error
	for _, file := range asset.Files {
		path := filepath.Join(root, asset.Destination, file.File)
		if keep[path] {
			continue // Shared with a surviving asset.
		}
		err := os.Remove(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) && firstErr == nil {
			firstErr = err
		}
		prune[filepath.Dir(path)] = true
	}
	return firstErr
}

// pruneEmptyDirectories removes now-empty directories (deepest first), climbing up
// toward `root` but never removing `root` itself. Best-effort: a non-empty directory
// fails os.Remove harmlessly and stops the climb.
func pruneEmptyDirectories(root string, dirs map[string]bool) {
	root = filepath.Clean(root)
	ordered := make([]string, 0, len(dirs))
	for dir := range dirs {
		ordered = append(ordered, filepath.Clean(dir))
	}
	// Deepest paths first, so children are removed before their parents.
	slices.SortFunc(ordered, func(a string, b string) int {
		return len(b) - len(a)
	})
	for _, start := range ordered {
		for dir := start; dir != root; dir = filepath.Dir(dir) {
			if os.Remove(dir) != nil {
				break
			}
		}
	}
}
