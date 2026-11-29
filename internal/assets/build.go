package assets

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// TODO: There should be a cross-module config file for settings like this.
const MANIFEST_NAME = "manifest.json"

// CreateAsset builds a manifest asset from a given directory, checksumming every file.
func CreateAsset(path string, name string) (Asset, error) {
	asset := Asset{}
	asset.Name = name
	asset.Dependencies = []string{}

	f := os.DirFS(path)
	err := fs.WalkDir(f, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Symlinks are structure, not content: opening one reads whatever it points at,
		// and one pointing at a directory can't be read at all. The compatibility runtime
		// is full of them, so they're recorded by the archive and skipped here.
		if (entry.Type() & fs.ModeSymlink) != 0 {
			return nil
		}

		if !entry.IsDir() {
			source, err := f.Open(path)
			if err != nil {
				return err
			}
			defer source.Close()
			checksum, err := checksumReader(source)
			if err != nil {
				return err
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			file := File{
				Checksum: checksum,
				File:     path,
			}
			asset.Files = append(asset.Files, file)
			asset.UnpackedSize += uint64(info.Size())
		}

		return nil
	})

	return asset, err
}

// CreateManifest builds a manifest from a given collection of asset files.
func CreateManifest(path string) (Manifest, error) {
	manifest := Manifest{}
	manifest.Version = 0

	f := os.DirFS(path)
	err := fs.WalkDir(f, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		entryName := strings.ToLower(entry.Name())
		hasJsonExtension := strings.HasSuffix(entryName, ".json")
		isManifestFile := entryName == MANIFEST_NAME
		if !entry.IsDir() && hasJsonExtension && !isManifestFile {
			file, err := f.Open(path)
			if err != nil {
				return err
			}
			defer file.Close()
			asset := Asset{}
			err = json.NewDecoder(file).Decode(&asset)
			if err != nil {
				return err
			}
			if len(asset.Files) == 0 {
				return fmt.Errorf("asset %q does not reference any files", path)
			}
			manifest.Assets = append(manifest.Assets, asset)
		}

		return nil
	})

	return manifest, err
}
