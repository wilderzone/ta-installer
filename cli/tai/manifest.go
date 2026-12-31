package main

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"wilderzone.org/tai/internal/assets"
	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/files"
	"wilderzone.org/tai/internal/format"
	"wilderzone.org/tai/internal/installation"
	"wilderzone.org/tai/internal/protocol"
)

// Read the content of the local manifest file.
func readManifest(console *Console, root string) (Manifest, error) {
	console.Log(protocol.READING_LOCAL_MANIFEST, filepath.Join(root, config.MANIFEST_NAME))
	return installation.ReadManifest(root)
}

// Retrieve a manifest file from the given repo URL.
func getManifest(ctx context.Context, console *Console, repo string) (Manifest, error) {
	manifest := Manifest{}
	source, err := url.JoinPath(repo, config.MANIFEST_NAME)
	if err != nil {
		return manifest, fmt.Errorf("build manifest URL: %w", err)
	}

	console.Log(protocol.DOWNLOADING_MANIFEST, source)
	response, err := get(ctx, source)
	if err != nil {
		return manifest, err
	}
	defer response.Body.Close()

	err = json.NewDecoder(response.Body).Decode(&manifest)
	if err != nil {
		return manifest, fmt.Errorf("decode manifest from %s: %w", source, err)
	}

	return manifest, nil
}

// Handle the "asset" command.
func GenerateAssetFile(ctx context.Context, console *Console, arguments arguments) error {
	// Create the asset.
	asset, err := assets.CreateAsset(arguments.path, arguments.name)
	if err != nil {
		return userErrorf(err, "Couldn't read the files in %s to build the asset.", arguments.path)
	}

	// Create the archive.
	archive, size, err := compressAsset(arguments.path, arguments.name)
	if err != nil {
		return userErrorf(err, "Couldn't create the asset archive at %s.", archive)
	}
	asset.PackedSize = size

	// Create the JSON file.
	parent := filepath.Dir(arguments.path)
	path := filepath.Join(parent, arguments.name + ".json")
	err = files.WriteJSON(path, asset)
	if err != nil {
		return userErrorf(err, "Couldn't write the asset file at %s.", path)
	}

	message := fmt.Sprintf("Created asset containing %d %s:", len(asset.Files), format.Plural(len(asset.Files), "file", "files"))
	message += fmt.Sprintf("\n  %s", path)
	message += fmt.Sprintf("\n  %s", archive)
	if size == 0 {
		message += "\nThe packed size needs to be entered manually."
	}
	console.Log(protocol.ASSET_CREATED, message)
	return nil
}

// compressAsset creates a zip file containing all files in the provided path.
// The zip file is created in the parent directory of path.
// Returns the full path and size of the zip file.
func compressAsset(path string, name string) (string, uint64, error) {
	parent := filepath.Dir(path)
	destination := filepath.Join(parent, name + ".zip")
	file, err := os.Create(destination)
	if err != nil {
		return destination, 0, err
	}
	defer file.Close()

	directory := os.DirFS(path)
	writer := zip.NewWriter(file)
	err = writer.AddFS(directory)
	if err != nil {
		return destination, 0, err
	}
	writer.Close()

	info, err := file.Stat()
	if err == nil {
		size := info.Size()
		return destination, uint64(size), nil
	}

	// The file size is not critical, so don't return stat errors.
	return destination, 0, nil
}

// Handle the "manifest" command.
func GenerateManifestFile(ctx context.Context, console *Console, arguments arguments) error {
	manifest, err := assets.CreateManifest(arguments.path, config.MANIFEST_NAME)
	if err != nil {
		return userErrorf(err, "Couldn't read the asset files in %s to build the manifest.", arguments.path)
	}
	// Catch a broken dependency graph here, rather than mid-install.
	err = assets.ValidateDependencies(manifest.Assets)
	if err != nil {
		return userErrorf(err, "The asset files in %s have a dependency problem: %s", arguments.path, err.Error())
	}
	path := filepath.Join(arguments.path, config.MANIFEST_NAME)
	err = installation.WriteManifest(arguments.path, manifest)
	if err != nil {
		return userErrorf(err, "Couldn't write the manifest file at %s.", path)
	}
	message := fmt.Sprintf("Created manifest containing %d %s: %s", len(manifest.Assets), format.Plural(len(manifest.Assets), "asset", "assets"), path)
	console.Log(protocol.MANIFEST_CREATED, message)
	return nil
}
