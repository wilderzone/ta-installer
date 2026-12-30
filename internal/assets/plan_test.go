package assets

import (
	"errors"
	"slices"
	"testing"
)

var AVAILABLE = Manifest{Version: 2, Assets: []Asset{dep("Core"), dep("Textures"), dep("Arx", "Core", "Textures"), dep("Raindance", "Core")}}

func TestPlanInstallAddsToAnInstallation(t *testing.T) {
	installed := Manifest{Version: 1, Assets: []Asset{dep("Core"), dep("Raindance", "Core")}}
	plan, err := PlanInstall(AVAILABLE, &installed, []string{"Arx"}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := names(plan.Required); !slices.Equal(got, []string{"Core", "Textures"}) {
		t.Errorf("got requirements of %q, want the core and the textures", got)
	}
	if got := names(plan.Download); !slices.Equal(got, []string{"Textures", "Arx"}) {
		t.Errorf("got downloads of %q, want everything but the core, which is already installed", got)
	}
	if got := names(plan.Manifest.Assets); !slices.Equal(got, []string{"Core", "Raindance", "Textures", "Arx"}) || plan.Manifest.Version != 1 {
		t.Errorf("got a manifest of v%d %q, want v1 with everything", plan.Manifest.Version, got)
	}
	if got := names(DifferenceByName(plan.Manifest.Assets, ExplicitAssets(plan.Manifest.Assets))); !slices.Equal(got, []string{"Textures"}) {
		t.Errorf("got %q as automatic, want only the textures", got)
	}
}

func TestPlanInstallRefusesWhatCantWork(t *testing.T) {
	if _, err := PlanInstall(AVAILABLE, nil, []string{"Nonexistent"}, nil); !errors.Is(err, ERROR_NO_MATCH) {
		t.Errorf("got %v, want ERROR_NO_MATCH", err)
	}
	_, err := PlanInstall(AVAILABLE, nil, nil, []string{"Textures"})
	excluded := &ExcludedError{}
	if !errors.As(err, &excluded) || excluded.Asset != "Arx" || excluded.Requirement != "Textures" {
		t.Errorf("got %v, want an ExcludedError for Arx and its textures", err)
	}
}

func TestPlanUpdateKeepsToWhatIsInstalled(t *testing.T) {
	core := dep("Core")
	core.Automatic = true
	// The installed version of the map didn't need the textures.
	installed := Manifest{Version: 1, Assets: []Asset{core, dep("Arx", "Core")}}
	manifest, err := PlanUpdate(AVAILABLE, installed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := names(manifest.Assets); !slices.Equal(got, []string{"Core", "Textures", "Arx"}) || manifest.Version != 2 {
		t.Errorf("got a manifest of v%d %q, want v2 with the map and what it needs", manifest.Version, got)
	}
	if got := names(ExplicitAssets(manifest.Assets)); !slices.Equal(got, []string{"Arx"}) {
		t.Errorf("got %q as asked for, want only the map", got)
	}
}

func TestPlanUninstallTakesWhatCantStay(t *testing.T) {
	core, textures := dep("Core"), dep("Textures")
	core.Automatic, textures.Automatic = true, true
	installed := []Asset{core, textures, dep("Arx", "Core", "Textures"), dep("Raindance", "Core")}

	for _, c := range []struct {
		remove     string
		dependents []string
		orphans    []string
	}{
		// Nothing else needs the textures, but the other map still needs the core.
		{"Arx", []string{}, []string{"Textures"}},
		{"Textures", []string{"Arx"}, []string{}},
	} {
		plan, err := PlanUninstall(installed, []string{c.remove}, nil)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", c.remove, err)
		}
		if got := names(plan.Dependents); !slices.Equal(got, c.dependents) {
			t.Errorf("%s: got dependents of %q, want %q", c.remove, got, c.dependents)
		}
		if got := names(plan.Orphans); !slices.Equal(got, c.orphans) {
			t.Errorf("%s: got orphans of %q, want %q", c.remove, got, c.orphans)
		}
		if got := names(plan.Remaining); !slices.Equal(got, []string{"Core", "Raindance"}) || len(plan.Remove) != 2 {
			t.Errorf("%s: got %q removed and %q remaining, want the core and the other map to remain", c.remove, names(plan.Remove), got)
		}
	}

	if _, err := PlanUninstall(installed, []string{"Nonexistent"}, nil); !errors.Is(err, ERROR_NO_MATCH) {
		t.Errorf("got %v, want ERROR_NO_MATCH", err)
	}
}
