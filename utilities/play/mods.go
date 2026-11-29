package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// TAMODS_ASSET is the name of the manifest asset that installs TAMods.
const TAMODS_ASSET = "TA Mods"

// TAMODS_DLL is the build of TAMods that's loaded, from the TAMods asset's destination.
const TAMODS_DLL = "TAMods.dll"

// ORIGINAL_SUFFIX marks the game's own copy of a DLL, while TAMods stands in for it.
const ORIGINAL_SUFFIX = ".tai-original"

// STAND_IN_DLLS are the game's text-to-speech libraries, one for each language, which TAMods
// stands in for: the game loads them as it starts, and loads TAMods along with them. TAMods
// takes the place of every one that's installed, the way T:A Launcher does it.
var STAND_IN_DLLS = []string{
	"FonixTtsDtSimpleFr.dll",
	"FonixTtsDtSimpleGr.dll",
	"FonixTtsDtSimpleIt.dll",
	"FonixTtsDtSimpleLa.dll",
	"FonixTtsDtSimpleSp.dll",
	"FonixTtsDtSimpleUk.dll",
	"FonixTtsDtSimpleUs.dll",
}

// installedManifest is the part of the installation's manifest that play reads.
type installedManifest struct {
	Assets []manifestAsset `json:"assets"`
}

type manifestAsset struct {
	Name        string         `json:"name"`
	Destination string         `json:"destination"`
	Files       []manifestFile `json:"files"`
}

type manifestFile struct {
	Checksum string `json:"checksum"`
	File     string `json:"file"`
}

// binariesDirectory returns the directory the game's executable and its DLLs are in.
func binariesDirectory(game string) string {
	return filepath.Join(game, "Binaries", "Win32")
}

// applyMods has TAMods stand in for the game's DLLs if it's installed, before the game starts,
// and copies its configuration to where TAMods looks for it.
//
// Nothing here stops the game from starting: if TAMods can't be applied, the game starts
// without it, and the reason is logged.
func applyMods(game string, log io.Writer) {
	// The game's own DLLs may not have been put back after the last game, if play didn't get
	// to do it (eg, the computer lost power). They're put back first, so that TAMods never
	// takes the place of a copy of itself, and the backups of the game's own are never lost.
	err := restoreOriginals(game)
	if err != nil {
		fmt.Fprintf(log, "Couldn't apply TAMods: the game's own DLLs couldn't be put back after the last game: %s\n", err.Error())
		return
	}

	manifest, err := readInstalledManifest(game)
	if err != nil {
		fmt.Fprintf(log, "Couldn't apply TAMods: %s\n", err.Error())
		return
	}
	tamods := tamodsPath(game, manifest)
	if tamods == "" {
		fmt.Fprintln(log, "TA Mods isn't installed, so the game starts without it")
		return
	}

	err = standIn(game, tamods)
	if err != nil {
		fmt.Fprintf(log, "Couldn't apply TAMods: %s\n", err.Error())
		err = restoreOriginals(game)
		if err != nil {
			fmt.Fprintf(log, "Couldn't put the game's own DLLs back: %s\n", err.Error())
		}
		return
	}
	fmt.Fprintf(log, "Applied TAMods from %s\n", tamods)

	documents, err := documentsDirectory(game)
	if err != nil {
		fmt.Fprintf(log, "Couldn't find TAMods' config directory: %s\n", err.Error())
		return
	}
	copyModConfig(game, manifest, configDirectory(documents), log)
}

// removeMods puts the game's own DLLs back once the game has exited, so the installation is
// as it was installed - and `verify` doesn't take TAMods for damage.
func removeMods(game string, log io.Writer) {
	err := restoreOriginals(game)
	if err != nil {
		fmt.Fprintf(log, "Couldn't put the game's own DLLs back: %s\n", err.Error())
	}
}

// readInstalledManifest reads the installation's manifest.
func readInstalledManifest(game string) (installedManifest, error) {
	manifest := installedManifest{}
	contents, err := os.ReadFile(filepath.Join(game, MANIFEST))
	if err != nil {
		return manifest, fmt.Errorf("read the manifest: %w", err)
	}
	err = json.Unmarshal(contents, &manifest)
	if err != nil {
		return manifest, fmt.Errorf("read the manifest: %w", err)
	}
	return manifest, nil
}

// tamodsPath returns where the installation's TAMods DLL is, or an empty string if TAMods
// isn't installed.
func tamodsPath(game string, manifest installedManifest) string {
	for _, asset := range manifest.Assets {
		if asset.Name == TAMODS_ASSET {
			return filepath.Join(game, asset.Destination, TAMODS_DLL)
		}
	}
	return ""
}

// standIn has the DLL at `tamods` take the place of each of the game's STAND_IN_DLLS. The
// game's own copy is set aside beside it, rather than held in memory, so that it survives
// play itself not getting to put it back.
func standIn(game string, tamods string) error {
	_, err := os.Stat(tamods)
	if err != nil {
		return err
	}

	for _, name := range STAND_IN_DLLS {
		path := filepath.Join(binariesDirectory(game), name)
		_, err := os.Stat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}

		err = os.Rename(path, path + ORIGINAL_SUFFIX)
		if err != nil {
			return err
		}
		err = copyFile(tamods, path)
		if err != nil {
			return err
		}
	}
	return nil
}

// restoreOriginals puts back each of the game's own DLLs that has been set aside, replacing
// TAMods. It carries on past a DLL that can't be put back, so that one doesn't keep the
// rest from being.
func restoreOriginals(game string) error {
	failures := []error{}
	for _, name := range STAND_IN_DLLS {
		path := filepath.Join(binariesDirectory(game), name)
		original := path + ORIGINAL_SUFFIX
		_, err := os.Stat(original)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		// A rename replaces TAMods in one step, so there's never a moment without either.
		if err == nil {
			err = os.Rename(original, path)
		}
		if err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

// copyFile writes a copy of the file at `source` to `destination`, which mustn't exist yet.
func copyFile(source string, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()

	output, err := os.OpenFile(destination, os.O_WRONLY | os.O_CREATE | os.O_EXCL, os.FileMode(0644))
	if err != nil {
		return err
	}
	_, err = io.Copy(output, input)
	if closeErr := output.Close(); err == nil {
		err = closeErr
	}
	return err
}
