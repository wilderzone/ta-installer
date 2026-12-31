package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wilderzone.org/tai/internal/assets"
)

// configGame creates an installation with Ubermenu's config.lua and one route, as the given
// version of their contents, and returns it with its manifest.
func configGame(t *testing.T, version string) (string, assets.Manifest) {
	t.Helper()
	game := t.TempDir()
	return game, configManifest(t, game, version)
}

// configManifest writes the given version of the installation's config files, and returns
// the manifest that lists them.
func configManifest(t *testing.T, game string, version string) assets.Manifest {
	t.Helper()
	files := map[string]string{
		"Mods/Ubermenu/config.lua": "require(\"presets/ubermenu/preset\") -- " + version,
		"Routes/arx.route":         "route " + version,
	}
	for path, contents := range files {
		writeFile(t, filepath.Join(game, path), contents)
	}

	return assets.Manifest{Assets: []assets.Asset{
		{Name: "Ubermenu", Destination: "/Mods/Ubermenu", Files: []assets.File{{Checksum: checksum(files["Mods/Ubermenu/config.lua"]), File: "config.lua"}}},
		{Name: "Routes", Destination: "/Routes", Files: []assets.File{{Checksum: checksum(files["Routes/arx.route"]), File: "arx.route"}}},
	}}
}

func writeFile(t *testing.T, path string, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), os.FileMode(0755)); err != nil {
		t.Fatalf("create directory: %v", err)
	}
	if err := os.WriteFile(path, []byte(contents), os.FileMode(0644)); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(contents)
}

func checksum(contents string) string {
	sum := sha256.Sum256([]byte(contents))
	return hex.EncodeToString(sum[:])
}

func TestConfigIsCopiedWhereTAModsLooksForIt(t *testing.T) {
	game, manifest := configGame(t, "v1")
	config := t.TempDir()

	copyModConfig(game, manifest, config, io.Discard)
	if got := readFile(t, filepath.Join(config, "config.lua")); !strings.HasSuffix(got, "v1") {
		t.Errorf("got config.lua %q, want Ubermenu's", got)
	}
	if got := readFile(t, filepath.Join(config, "routes", "arx.route")); got != "route v1" {
		t.Errorf("got route %q, want the installation's", got)
	}
}

func TestConfigUpdatesOnlyTheCopiesNobodyHasChanged(t *testing.T) {
	game, manifest := configGame(t, "v1")
	config := t.TempDir()
	copyModConfig(game, manifest, config, io.Discard)
	// The user changes their config.lua, but not the route.
	writeFile(t, filepath.Join(config, "config.lua"), "-- mine")

	manifest = configManifest(t, game, "v2")
	copyModConfig(game, manifest, config, io.Discard)
	if got := readFile(t, filepath.Join(config, "config.lua")); got != "-- mine" {
		t.Errorf("got config.lua %q, want the user's own kept", got)
	}
	if got := readFile(t, filepath.Join(config, "routes", "arx.route")); got != "route v2" {
		t.Errorf("got route %q, want it updated", got)
	}
}

func TestConfigLeavesOtherFilesAlone(t *testing.T) {
	game, manifest := configGame(t, "v1")
	config := t.TempDir()
	// A config.lua that was there first (eg, from T:A Launcher).
	writeFile(t, filepath.Join(config, "config.lua"), "-- theirs")

	copyModConfig(game, manifest, config, io.Discard)
	if got := readFile(t, filepath.Join(config, "config.lua")); got != "-- theirs" {
		t.Errorf("got config.lua %q, want the existing one kept", got)
	}
	// Not even once the installation's own is updated.
	copyModConfig(game, configManifest(t, game, "v2"), config, io.Discard)
	if got := readFile(t, filepath.Join(config, "config.lua")); got != "-- theirs" {
		t.Errorf("got config.lua %q, want the existing one kept", got)
	}
}

func TestConfigThatWasDeletedStaysDeleted(t *testing.T) {
	game, manifest := configGame(t, "v1")
	config := t.TempDir()
	copyModConfig(game, manifest, config, io.Discard)
	// Ubermenu is turned off.
	if err := os.Remove(filepath.Join(config, "config.lua")); err != nil {
		t.Fatalf("remove config.lua: %v", err)
	}

	copyModConfig(game, manifest, config, io.Discard)
	if _, err := os.Stat(filepath.Join(config, "config.lua")); err == nil {
		t.Error("got config.lua copied again, want it to stay deleted")
	}
}

func TestConfigIsntCopiedFromADamagedInstallation(t *testing.T) {
	game, manifest := configGame(t, "v1")
	config := t.TempDir()
	writeFile(t, filepath.Join(game, "Routes", "arx.route"), "damaged")

	log := strings.Builder{}
	copyModConfig(game, manifest, config, &log)
	if _, err := os.Stat(filepath.Join(config, "routes", "arx.route")); err == nil {
		t.Error("got a damaged route copied")
	}
	if !strings.Contains(log.String(), "damaged") {
		t.Errorf("got log %q, want the damage explained", log.String())
	}
	// Nothing is left behind of the attempt.
	if leftovers, _ := filepath.Glob(filepath.Join(config, "routes", "*.tai-new")); len(leftovers) != 0 {
		t.Errorf("got %v left behind", leftovers)
	}
}

func TestConfigDirectoryFollowsTheGamesSpelling(t *testing.T) {
	documents := t.TempDir()
	existing := filepath.Join(documents, "My Games", "Tribes Ascend", "TribesGame", "Config")
	if err := os.MkdirAll(existing, os.FileMode(0755)); err != nil {
		t.Fatalf("create the game's config directory: %v", err)
	}
	if got := configDirectory(documents); got != existing {
		t.Errorf("got %s, want the game's own %s", got, existing)
	}
}

func TestConfigCopyIsSummarisedInTheLog(t *testing.T) {
	game, manifest := configGame(t, "v1")
	config := t.TempDir()
	first := strings.Builder{}
	copyModConfig(game, manifest, config, &first)
	if !strings.Contains(first.String(), config) || !strings.Contains(first.String(), "\t2 copied\n\t0 updated\n\t0 already up to date\n") {
		t.Errorf("got log %q, want the directory and both files copied", first.String())
	}

	// The user changes their config.lua, then the installation is updated.
	writeFile(t, filepath.Join(config, "config.lua"), "-- mine")
	second := strings.Builder{}
	copyModConfig(game, configManifest(t, game, "v2"), config, &second)
	if !strings.Contains(second.String(), "\t0 copied\n\t1 updated\n\t0 already up to date\n\t0 not copied by play\n\t1 changed since they were copied\n") {
		t.Errorf("got log %q, want the route updated and config.lua kept", second.String())
	}
	if !strings.Contains(second.String(), "Not updated, because it's been changed since it was copied: config.lua") {
		t.Errorf("got log %q, want config.lua named", second.String())
	}
}

func TestConfigThatsAlreadyIdenticalIsUpdatedLater(t *testing.T) {
	game, manifest := configGame(t, "v1")
	config := t.TempDir()
	// The same files, put there first by something else (eg, T:A Launcher).
	writeFile(t, filepath.Join(config, "config.lua"), readFile(t, filepath.Join(game, "Mods", "Ubermenu", "config.lua")))
	writeFile(t, filepath.Join(config, "routes", "arx.route"), "route v1")

	log := strings.Builder{}
	copyModConfig(game, manifest, config, &log)
	if !strings.Contains(log.String(), "\t0 copied\n\t0 updated\n\t2 already up to date\n\t0 not copied by play\n") {
		t.Errorf("got log %q, want both files taken as up to date", log.String())
	}

	copyModConfig(game, configManifest(t, game, "v2"), config, io.Discard)
	if got := readFile(t, filepath.Join(config, "routes", "arx.route")); got != "route v2" {
		t.Errorf("got route %q, want it updated", got)
	}
}

func TestConfigBroughtUpToDateElsewhereIsntCountedAsChanged(t *testing.T) {
	game, manifest := configGame(t, "v1")
	config := t.TempDir()
	copyModConfig(game, manifest, config, io.Discard)
	// Something else (eg, T:A Launcher) updates the route to the installation's next version.
	writeFile(t, filepath.Join(config, "routes", "arx.route"), "route v2")

	log := strings.Builder{}
	copyModConfig(game, configManifest(t, game, "v2"), config, &log)
	if !strings.Contains(log.String(), "\t0 copied\n\t1 updated\n\t1 already up to date\n\t0 not copied by play\n\t0 changed since they were copied\n") {
		t.Errorf("got log %q, want config.lua updated and the route up to date", log.String())
	}
	if got := readConfigRecord(config)["routes/arx.route"]; got != checksum("route v2") {
		t.Errorf("got the route recorded as %q, want its new version", got)
	}
}
