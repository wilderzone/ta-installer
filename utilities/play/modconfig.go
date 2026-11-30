package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// CONFIG_ASSETS are the assets that TAMods reads from its config directory rather than from
// the installation, each with the subdirectory of the config directory it belongs in.
var CONFIG_ASSETS = map[string]string{
	"Ubermenu": "",
	"Routes":   "routes",
}

// CONFIG_RECORD_NAME is the file in TAMods' config directory that records the checksum of
// each file copied into it, keyed by the file's path within the directory.
const CONFIG_RECORD_NAME = ".tai-copied.json"

// configDirectory returns TAMods' config directory, given the user's documents directory.
// It's the game's own config directory as well.
//
// Each part of the path that already exists is used as it's spelled on disk. Windows ignores
// the difference, but on Linux the game's paths are mapped onto a filesystem that doesn't: the
// game's own directory may be spelled "Config", and creating a "config" beside it would split
// the configuration between the two.
func configDirectory(documents string) string {
	path := documents
	for _, part := range []string{"My Games", "Tribes Ascend", "TribesGame", "config"} {
		path = filepath.Join(path, existingName(path, part))
	}
	return path
}

// existingName returns the name of the entry in `directory` that matches `name` ignoring
// case, or `name` itself if there isn't one.
func existingName(directory string, name string) string {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return name
	}
	for _, entry := range entries {
		if strings.EqualFold(entry.Name(), name) {
			return entry.Name()
		}
	}
	return name
}

// configOutcome is what happened to one of the files copied into TAMods' config directory.
type configOutcome int

const (
	CONFIG_COPIED     configOutcome = iota // There wasn't one there, so it was copied.
	CONFIG_UPDATED                         // The copy there was out of date and unchanged, so it was replaced.
	CONFIG_UP_TO_DATE                      // The file there was already the installation's version.
	CONFIG_NOT_COPIED                      // The file there wasn't put there by play, and differs from the installation's, so it was left alone.
	CONFIG_EDITED                          // The copy there was out of date, but it's been changed, so it was left alone.
	CONFIG_DELETED                         // The copy there has been deleted, so it stayed deleted.
)

// copyModConfig copies the installation's CONFIG_ASSETS into TAMods' config directory, where
// TAMods looks for them, and logs what happened to them.
//
// The files there are the user's: Ubermenu saves its settings into its own files, and
// config.lua is there to be edited. So a file is only copied where there isn't one yet, and
// is only updated (when the installation has a newer version) while it's still exactly as it
// was copied. A file that someone else put there is treated as a copy only if it's exactly the
// installation's version. Any other file, or a copy that's been changed or deleted since it
// was copied, is left as it is.
func copyModConfig(game string, manifest installedManifest, config string, log io.Writer) {
	fmt.Fprintf(log, "TAMods' config directory: %s\n", config)

	record := readConfigRecord(config)
	counts := map[configOutcome]int{}
	failed := 0
	changed := false
	edited := []string{}
	for _, asset := range manifest.Assets {
		subdirectory, ok := CONFIG_ASSETS[asset.Name]
		if !ok {
			continue
		}
		for _, file := range asset.Files {
			key := filepath.ToSlash(filepath.Join(subdirectory, file.File))
			source := filepath.Join(game, asset.Destination, file.File)
			destination := filepath.Join(config, subdirectory, file.File)
			outcome, err := copyConfigFile(source, destination, file.Checksum, record[key])
			if err != nil {
				fmt.Fprintf(log, "Couldn't copy %s into TAMods' config directory: %s\n", key, err.Error())
				failed++
				continue
			}
			counts[outcome]++
			switch outcome {
				case CONFIG_COPIED, CONFIG_UPDATED, CONFIG_UP_TO_DATE:
					if record[key] != file.Checksum {
						record[key] = file.Checksum
						changed = true
					}
				case CONFIG_EDITED:
					edited = append(edited, key)
			}
		}
	}

	fmt.Fprintf(log, "TAMods' config files: %d copied, %d updated, %d already up to date, %d not copied by play, %d changed since they were copied, %d deleted since they were copied, %d failed\n",
		counts[CONFIG_COPIED], counts[CONFIG_UPDATED], counts[CONFIG_UP_TO_DATE], counts[CONFIG_NOT_COPIED], counts[CONFIG_EDITED], counts[CONFIG_DELETED], failed)
	for _, key := range edited {
		fmt.Fprintf(log, "Not updated, because it's been changed since it was copied: %s\n", key)
	}

	if !changed {
		return
	}
	err := writeConfigRecord(config, record)
	if err != nil {
		fmt.Fprintf(log, "Couldn't record the files copied into TAMods' config directory: %s\n", err.Error())
	}
}

// copyConfigFile copies the installation's file at `source` to `destination` in TAMods' config
// directory, unless the user's copy there should be left alone, and reports what it did.
// `recorded` is the checksum of the copy last made there, or empty if none was.
func copyConfigFile(source string, destination string, checksum string, recorded string) (configOutcome, error) {
	outcome := CONFIG_COPIED
	_, err := os.Stat(destination)
	switch {
		case errors.Is(err, fs.ErrNotExist):
			// One that was copied and has since been deleted stays deleted (eg, a config.lua
			// removed to turn Ubermenu off).
			if recorded != "" {
				return CONFIG_DELETED, nil
			}

		case err != nil:
			return 0, err

		case recorded == "":
			// A file that's exactly the installation's version (eg, set up by T:A Launcher)
			// is taken on as a copy, so it's updated along with the installation. Anything
			// else might be the user's own, so it's left alone.
			current, err := checksumFile(destination)
			if err != nil {
				return 0, err
			}
			if current != checksum {
				return CONFIG_NOT_COPIED, nil
			}
			return CONFIG_UP_TO_DATE, nil

		case recorded == checksum:
			return CONFIG_UP_TO_DATE, nil

		default:
			// An out-of-date copy is only replaced if it's still as it was copied. One that's
			// already been brought up to date some other way (eg, by T:A Launcher) is accepted
			// as the new copy, rather than counted as changed.
			current, err := checksumFile(destination)
			if err != nil {
				return 0, err
			}
			if current == checksum {
				return CONFIG_UP_TO_DATE, nil
			}
			if current != recorded {
				return CONFIG_EDITED, nil
			}
			outcome = CONFIG_UPDATED
	}

	return outcome, replaceFile(source, destination, checksum)
}

// replaceFile writes a copy of the file at `source` to `destination`, after checking it against
// `checksum`. The copy is written beside the destination first, and then moved over it, so
// that a copy that fails part-way never leaves a broken file in its place.
func replaceFile(source string, destination string, checksum string) error {
	err := os.MkdirAll(filepath.Dir(destination), os.FileMode(0755))
	if err != nil {
		return err
	}
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()

	temporary := destination + ".tai-new"
	output, err := os.Create(temporary)
	if err != nil {
		return err
	}
	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(output, hash), input)
	if closeErr := output.Close(); err == nil {
		err = closeErr
	}
	if err == nil && hex.EncodeToString(hash.Sum(nil)) != checksum {
		err = errors.New("the installation's copy is damaged (run verify to repair it)")
	}
	if err != nil {
		_ = os.Remove(temporary)
		return err
	}
	return os.Rename(temporary, destination)
}

// checksumFile returns the checksum of the file at `path`, as the manifest writes them.
func checksumFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	_, err = io.Copy(hash, file)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// readConfigRecord reads the record of the files copied into TAMods' config directory. A record
// that's missing or unreadable is an empty one: every file there is then treated as the user's.
func readConfigRecord(config string) map[string]string {
	record := map[string]string{}
	contents, err := os.ReadFile(filepath.Join(config, CONFIG_RECORD_NAME))
	if err != nil {
		return record
	}
	_ = json.Unmarshal(contents, &record)
	// A record of "null" would otherwise leave no record to add to.
	if record == nil {
		record = map[string]string{}
	}
	return record
}

// writeConfigRecord replaces the record of the files copied into TAMods' config directory.
func writeConfigRecord(config string, record map[string]string) error {
	contents, err := json.MarshalIndent(record, "", "\t")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(config, CONFIG_RECORD_NAME), contents, os.FileMode(0644))
}
