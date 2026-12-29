// Package installation finds an installation of the game, and reads and writes its manifest.
package installation

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"wilderzone.org/tai/internal/assets"
	"wilderzone.org/tai/internal/config"
)

// Locate finds the installation that this executable was installed into, confirmed by the
// manifest at its root. It returns that root, and the directory within it that this executable
// shares with the other installation utilities.
func Locate() (root string, utilities string, err error) {
	executable, err := os.Executable()
	if err != nil {
		return "", "", err
	}
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return "", "", err
	}

	// The game's root is the parent of the utilities directory.
	utilities = filepath.Dir(resolved)
	root = filepath.Dir(utilities)
	_, err = os.Stat(filepath.Join(root, config.MANIFEST_NAME))
	if err != nil {
		return "", "", fmt.Errorf("no installation found at %s: %w", root, err)
	}

	return root, utilities, nil
}

// BinariesDirectory returns the directory that the game's executable and its DLLs are in.
func BinariesDirectory(root string) string {
	return filepath.Join(root, "Binaries", "Win32")
}

// ReadManifest reads the installation's manifest.
func ReadManifest(root string) (assets.Manifest, error) {
	manifest := assets.Manifest{}
	source := filepath.Join(root, config.MANIFEST_NAME)
	file, err := os.Open(source)
	if err != nil {
		return manifest, fmt.Errorf("open manifest %s: %w", source, err)
	}
	defer file.Close()

	err = json.NewDecoder(file).Decode(&manifest)
	if err != nil {
		return manifest, fmt.Errorf("decode manifest %s: %w", source, err)
	}

	return manifest, nil
}

// WriteManifest replaces the installation's manifest.
func WriteManifest(root string, manifest assets.Manifest) error {
	destination := filepath.Join(root, config.MANIFEST_NAME)
	file, err := os.Create(destination)
	if err != nil {
		return fmt.Errorf("create manifest %s: %w", destination, err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "\t")
	err = encoder.Encode(manifest)
	if err != nil {
		return fmt.Errorf("encode manifest %s: %w", destination, err)
	}

	return nil
}
