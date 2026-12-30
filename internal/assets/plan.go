package assets

import (
	"errors"
	"fmt"
	"slices"
)

// ERROR_NO_MATCH means that a filter didn't match any assets.
var ERROR_NO_MATCH = errors.New("no assets match the filter")

// ExcludedError means that a selected asset depends on one that the user has excluded.
type ExcludedError struct {
	Asset       string
	Requirement string
}

func (e *ExcludedError) Error() string {
	return fmt.Sprintf("%q requires %q, which is excluded", e.Asset, e.Requirement)
}

// InstallPlan describes what is required to install a selection of assets.
type InstallPlan struct {
	// The assets that weren't selected, but that the selection depends on.
	Required []Asset
	Download []Asset
	// The installation's new manifest.
	Manifest Manifest
}

// PlanInstall works out how to install the available assets that match the filter, along with
// whatever they depend on. `installed` is the installation's manifest, or nil if there isn't one.
func PlanInstall(available Manifest, installed *Manifest, include []string, exclude []string) (InstallPlan, error) {
	selected := FilterAssets(available.Assets, include, exclude)
	if len(selected) == 0 {
		return InstallPlan{}, ERROR_NO_MATCH
	}
	closure, err := ResolveDependencies(available.Assets, selected)
	if err != nil {
		return InstallPlan{}, err
	}

	// `include` only under-specifies the selection, so missing dependencies are added
	// to it. `exclude` is the user explicitly ruling an asset out, so silently
	// installing it anyway would be wrong.
	required := DifferenceByName(closure, selected)
	for _, asset := range required {
		if MatchesTerms(asset, exclude) {
			return InstallPlan{}, &ExcludedError{Asset: DependentOf(closure, asset.Name), Requirement: asset.Name}
		}
	}

	// A fresh install adopts the available version. Otherwise, keep the older version so
	// that a later update still reconciles every asset.
	existing := []Asset{}
	version := available.Version
	if installed != nil {
		existing = installed.Assets
		version = min(version, installed.Version)
	}

	return InstallPlan{
		Required: required,
		// An already-installed dependency is left alone - reinstalling it could mean
		// re-downloading the entire game just to add a small asset, and repairing a damaged
		// asset is `verify`'s job.
		Download: DifferenceByName(closure, IntersectByName(required, existing)),
		Manifest: Manifest{
			Assets:  ApplyAutomatic(MergeAssets(existing, closure), selected, existing),
			Version: version,
		},
	}, nil
}

// PlanUpdate determines what the installation's manifest will be once it's updated to the available version.
func PlanUpdate(available Manifest, installed Manifest) (Manifest, error) {
	// Restrict the update to the assets that are actually installed, so a subset
	// install is not re-expanded to the full catalogue. Resolving from there picks up
	// any dependency the new version has added, which would otherwise leave the
	// installation broken.
	closure, err := ResolveDependencies(available.Assets, IntersectByName(available.Assets, installed.Assets))
	if err != nil {
		return Manifest{}, err
	}
	return Manifest{
		Assets:  ApplyAutomatic(closure, ExplicitAssets(installed.Assets), installed.Assets),
		Version: available.Version,
	}, nil
}

// UninstallPlan describes what removing a selection of assets involves.
type UninstallPlan struct {
	// The assets that weren't selected, but that depend on the selection.
	Dependents []Asset
	// The assets that were only installed for something that's being removed.
	Orphans []Asset
	// Everything to remove: the selection, its dependents, and the orphans.
	Remove []Asset
	// What stays installed. If there's nothing left, neither is there an installation.
	Remaining []Asset
}

// PlanUninstall determines what to remove along with the installed assets that match the filter.
// Without a filter, that's all of them.
func PlanUninstall(installed []Asset, remove []string, keep []string) (UninstallPlan, error) {
	selected := FilterAssets(installed, remove, keep)
	if len(selected) == 0 && (len(remove) != 0 || len(keep) != 0) {
		return UninstallPlan{}, ERROR_NO_MATCH
	}

	// An asset left without something it depends on wouldn't work, so anything that
	// requires a removed asset has to be removed as well.
	dependents := DependentsOf(installed, selected)

	// Assets that were only installed to satisfy a dependency are pruned once nothing
	// needs them any more.
	remaining, orphans := PruneOrphans(DifferenceByName(installed, slices.Concat(selected, dependents)))

	return UninstallPlan{
		Dependents: dependents,
		Orphans:    orphans,
		Remove:     slices.Concat(selected, dependents, orphans),
		Remaining:  remaining,
	}, nil
}
