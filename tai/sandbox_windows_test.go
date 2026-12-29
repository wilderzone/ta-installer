package main

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
	"wilderzone.org/tai/internal/config"
)

// PACKAGED_FILES has a file from each of the packages that TAI looks after itself.
var PACKAGED_FILES = []string{"Installer/play.exe"}

// enterSandbox points everything outside the installation at the given home. Without this, the
// CLI would create and delete the real user's shortcuts, settings, and Registry entry.
func enterSandbox(home string) {
	config.UNINSTALLER_REGISTRY_PATH = sandboxRegistryPath(home)
	getSpecialFolder = func(folder string) (string, error) {
		path := filepath.Join(home, folder)
		return path, os.MkdirAll(path, os.FileMode(0755))
	}
	directXInstalled = func() bool { return true }
}

// cleanSandbox removes what a sandbox leaves in the Registry, if anything.
func cleanSandbox(home string) {
	_ = registry.DeleteKey(registry.CURRENT_USER, sandboxRegistryPath(home))
}

// sandboxRegistryPath returns the location of a sandbox's own Registry entry for the
// uninstaller. Windows doesn't look for installed programs here.
func sandboxRegistryPath(home string) string {
	return `SOFTWARE\tai-test ` + strings.ReplaceAll(home, `\`, "/")
}

// publishRuntime does nothing here: Windows runs the game without a compatibility layer.
func (r *repository) publishRuntime() {}
