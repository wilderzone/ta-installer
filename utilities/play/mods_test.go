package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/installation"
)

// moddableGame creates an installation with two of the game's DLLs, and TAMods if `withMods`.
func moddableGame(t *testing.T, withMods bool) string {
	t.Helper()
	game := t.TempDir()
	write := func(path string, contents string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), os.FileMode(0755)); err != nil {
			t.Fatalf("create directory: %v", err)
		}
		if err := os.WriteFile(path, []byte(contents), os.FileMode(0644)); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}

	write(filepath.Join(installation.BinariesDirectory(game), "FonixTtsDtSimpleUs.dll"), "original Us")
	write(filepath.Join(installation.BinariesDirectory(game), "FonixTtsDtSimpleUk.dll"), "original Uk")
	manifest := `{"assets":[{"name":"Core","destination":"/Binaries/Win32"}]}`
	if withMods {
		manifest = `{"assets":[{"name":"Core","destination":"/Binaries/Win32"},{"name":"TA Mods","destination":"/Mods/TAMods","files":[{"checksum":"` + checksum("tamods") + `","file":"TAMods.dll"}]}]}`
		write(filepath.Join(game, "Mods", "TAMods", config.TAMODS_DLL), "tamods")
	}
	write(filepath.Join(game, config.MANIFEST_NAME), manifest)
	return game
}

// readDLL returns the contents of one of the game's DLLs.
func readDLL(t *testing.T, game string, name string) string {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join(installation.BinariesDirectory(game), name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(contents)
}

// setAside lists the game's DLLs that are currently set aside.
func setAside(t *testing.T, game string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(installation.BinariesDirectory(game), "*" + ORIGINAL_SUFFIX))
	if err != nil {
		t.Fatalf("list the set-aside DLLs: %v", err)
	}
	return matches
}

func TestModsStandInForTheGamesDLLsUntilTheGameExits(t *testing.T) {
	game := moddableGame(t, true)

	applyMods(game, io.Discard)
	for _, name := range []string{"FonixTtsDtSimpleUs.dll", "FonixTtsDtSimpleUk.dll"} {
		if got := readDLL(t, game, name); got != "tamods" {
			t.Errorf("got %q in %s, want TAMods", got, name)
		}
	}
	// The DLLs the installation doesn't have aren't created.
	if _, err := os.Stat(filepath.Join(installation.BinariesDirectory(game), "FonixTtsDtSimpleFr.dll")); err == nil {
		t.Error("got a DLL the game didn't have")
	}

	removeMods(game, io.Discard)
	if got := readDLL(t, game, "FonixTtsDtSimpleUs.dll"); got != "original Us" {
		t.Errorf("got %q, want the game's own DLL back", got)
	}
	if got := readDLL(t, game, "FonixTtsDtSimpleUk.dll"); got != "original Uk" {
		t.Errorf("got %q, want the game's own DLL back", got)
	}
	if leftovers := setAside(t, game); len(leftovers) != 0 {
		t.Errorf("got %v left set aside, want none", leftovers)
	}
}

func TestModsRecoverFromAGameThatWasntCleanedUpAfter(t *testing.T) {
	game := moddableGame(t, true)
	// The last game was modded, but play didn't get to put the DLLs back.
	applyMods(game, io.Discard)

	// Applying again mustn't set TAMods aside as though it were the game's own.
	applyMods(game, io.Discard)
	removeMods(game, io.Discard)
	if got := readDLL(t, game, "FonixTtsDtSimpleUs.dll"); got != "original Us" {
		t.Errorf("got %q, want the game's own DLL back", got)
	}
}

func TestModsAreRemovedEvenOnceTAModsIsUninstalled(t *testing.T) {
	game := moddableGame(t, true)
	applyMods(game, io.Discard)
	// TAMods is uninstalled before play gets to put the DLLs back.
	unmodded := moddableGame(t, false)
	if err := os.Rename(filepath.Join(unmodded, config.MANIFEST_NAME), filepath.Join(game, config.MANIFEST_NAME)); err != nil {
		t.Fatalf("replace the manifest: %v", err)
	}

	applyMods(game, io.Discard)
	if got := readDLL(t, game, "FonixTtsDtSimpleUs.dll"); got != "original Us" {
		t.Errorf("got %q, want the game's own DLL back", got)
	}
}

func TestModsAreSkippedWhenTAModsIsMissing(t *testing.T) {
	game := moddableGame(t, true)
	if err := os.Remove(filepath.Join(game, "Mods", "TAMods", config.TAMODS_DLL)); err != nil {
		t.Fatalf("remove TAMods: %v", err)
	}

	log := strings.Builder{}
	applyMods(game, &log)
	if got := readDLL(t, game, "FonixTtsDtSimpleUs.dll"); got != "original Us" {
		t.Errorf("got %q, want the game's own DLL untouched", got)
	}
	if leftovers := setAside(t, game); len(leftovers) != 0 {
		t.Errorf("got %v set aside, want none", leftovers)
	}
	if !strings.Contains(log.String(), "Couldn't apply TAMods") {
		t.Errorf("got log %q, want the reason TAMods wasn't applied", log.String())
	}
}

func TestModsAreOnlyAppliedWhenInstalled(t *testing.T) {
	game := moddableGame(t, false)
	applyMods(game, io.Discard)
	if got := readDLL(t, game, "FonixTtsDtSimpleUs.dll"); got != "original Us" {
		t.Errorf("got %q, want the game's own DLL untouched", got)
	}
}

func TestModsArentAppliedFromADamagedInstallation(t *testing.T) {
	game := moddableGame(t, true)
	if err := os.WriteFile(filepath.Join(game, "Mods", "TAMods", config.TAMODS_DLL), []byte("damaged"), os.FileMode(0644)); err != nil {
		t.Fatalf("damage TAMods: %v", err)
	}

	log := strings.Builder{}
	applyMods(game, &log)
	for _, name := range []string{"FonixTtsDtSimpleUs.dll", "FonixTtsDtSimpleUk.dll"} {
		if got := readDLL(t, game, name); !strings.HasPrefix(got, "original") {
			t.Errorf("got %q in %s, want the game's own DLL untouched", got, name)
		}
	}
	// Neither the game's own DLLs nor a partial copy of TAMods are left beside them.
	leftovers, err := filepath.Glob(filepath.Join(installation.BinariesDirectory(game), "*.tai-*"))
	if err != nil {
		t.Fatalf("list the leftovers: %v", err)
	}
	if len(leftovers) != 0 {
		t.Errorf("got %v left beside the game's DLLs, want none", leftovers)
	}
	if !strings.Contains(log.String(), "damaged") {
		t.Errorf("got log %q, want the damage explained", log.String())
	}
}
