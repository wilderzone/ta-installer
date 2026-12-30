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
		proceed := arguments.yes || console.Prompt(protocol.PROMPT_UNINSTALL_ANYWAY)
		if !proceed {
			return nil
		}
		return removeInstallation(ctx, console, arguments.path, arguments.removeSettings)
	}

	// Determine which assets to remove. `--remove` maps to include and `--keep` to
	// exclude, so assets.FilterAssets yields the delete-set for every combination (and no
	// filter selects every asset).
	// Clone the result: with no filter, assets.FilterAssets returns its input, and the appends
	// below would otherwise write through to the manifest's own assets.
	toRemove := slices.Clone(assets.FilterAssets(installed.Assets, arguments.remove, arguments.keep))
	if filterProvided && len(toRemove) == 0 {
		return userErrorf(nil, "No installed assets matched the provided filters. Nothing will be uninstalled.")
	}

	// An asset left without something it depends on wouldn't work, so anything that
	// requires a removed asset has to be removed as well.
	dependents := assets.DependentsOf(installed.Assets, toRemove)
	toRemove = append(toRemove, dependents...)

	// Assets that were only installed to satisfy a dependency are pruned once nothing
	// needs them any more.
	survivors, orphans := assets.PruneOrphans(assets.DifferenceByName(installed.Assets, toRemove))
	toRemove = append(toRemove, orphans...)

	if len(dependents) != 0 {
		console.Log(protocol.UNINSTALL_DEPENDENTS, assets.AssetNames(dependents))
	}
	if len(orphans) != 0 {
		console.Log(protocol.UNINSTALL_ORPHANS, assets.AssetNames(orphans))
	}

	// If nothing would remain installed, remove the entire installation.
	if len(survivors) == 0 {
		if filterProvided {
			console.Log(protocol.UNINSTALL_MATCHED_ALL)
		}
		// This line is the question itself, so it's only worth printing when it will be asked.
		if !arguments.yes {
			console.Log(protocol.UNINSTALL_EVERYTHING)
		}
		proceed := arguments.yes || console.Prompt(protocol.PROMPT_PROCEED)
		if !proceed {
			return userErrorf(nil, "Uninstall cancelled.")
		}
		return removeInstallation(ctx, console, arguments.path, arguments.removeSettings)
	}

	// Confirm before removing assets the filters didn't name. Orphaned dependencies
	// aren't confirmed - they were TAI's own doing, not the user's.
	if len(dependents) != 0 {
		proceed := arguments.yes || console.Prompt(protocol.PROMPT_PROCEED)
		if !proceed {
			return userErrorf(nil, "Uninstall cancelled.")
		}
	}

	// Surgically remove only the selected assets' files.
	console.Log(protocol.UNINSTALLING)
	survivorFiles := assetFilePaths(arguments.path, survivors)
	counter := console.Count(len(toRemove), "Removing")
	defer counter.Done()
	removed := []Asset{}
	prune := map[string]bool{}
	for _, asset := range toRemove {
		// Stop before rewriting the manifest: leaving it listing the assets that are
		// only half-removed is what lets another `uninstall` finish the job.
		if err := ctx.Err(); err != nil {
			return err
		}
		message := asset.Name
		err := removeAssetFiles(arguments.path, asset, survivorFiles, prune)
		if err != nil {
			message += ": " + console.Red("Failed") + ": " + err.Error()
		} else {
			message += ": " + console.Green("Removed")
			removed = append(removed, asset)
		}
		counter.Next(message)
	}
	pruneEmptyDirectories(arguments.path, prune)

	// Rewrite the manifest so it reflects the assets that remain installed, including any that
	// couldn't be removed, so that another `uninstall` can try again. Keep the existing
	// version - the surviving assets are unchanged.
	remaining := assets.DifferenceByName(installed.Assets, removed)
	err = installation.WriteManifest(arguments.path, Manifest{Assets: remaining, Version: installed.Version})
	if err != nil {
		return userErrorf(err, "Removed the assets, but couldn't update the manifest at %s.", arguments.path)
	}

	// The game is still installed, so keep the uninstaller's Registry entry up to date.
	err = addUninstallerToRegistry(arguments.path, installed.Version, true)
	console.Detail("add uninstaller to registry", err)

	if len(removed) == 0 {
		console.Report(protocol.UNINSTALL_FAILURE)
	} else if len(removed) != len(toRemove) {
		console.Report(protocol.UNINSTALL_PARTIAL, arguments.path)
	} else {
		console.Log(protocol.UNINSTALL_SUCCESS)
	}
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
		message := entry.Name()
		path := filepath.Join(root, entry.Name())
		err = os.RemoveAll(path)
		if err != nil {
			message += ": " + console.Red("Failed") + ": " + err.Error()
			failed += 1
		} else {
			message += ": " + console.Green("Removed")
			removed += 1
		}
		counter.Next(message)
	}

	// Whatever is left keeps the shortcuts and the Registry entry pointing at a
	// real installation, so those stay until the removal actually completes.
	if failed != 0 {
		if removed == 0 {
			console.Report(protocol.UNINSTALL_FAILURE)
		} else {
			console.Report(protocol.UNINSTALL_PARTIAL, root)
		}
		return nil
	}

	// Remove the external Start Menu and Desktop shortcuts (best-effort).
	if err := removeShortcuts(root); err != nil {
		console.Log(protocol.SHORTCUTS_REMOVE_FAILURE)
		console.Detail("remove shortcuts", err)
	}
	if includeSettings {
		removeSettings(console)
	}
	err = removeUninstallerFromRegistry()
	console.Detail("remove uninstaller from registry", err)

	console.Log(protocol.UNINSTALL_SUCCESS)
	return nil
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
