package main

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"wilderzone.org/tai/internal/config"
)

// PACKAGED_FILES has a file from each of the packages that TAI looks after itself.
var PACKAGED_FILES = []string{"Installer/play.exe"}

// WITHOUT_DIRECTX is a file that has a sandbox go without DirectX, if it's in the sandbox's home.
const WITHOUT_DIRECTX = "without-directx"

// enterSandbox points everything outside the installation at the given home. Without this, the
// CLI would create and delete the real user's shortcuts, settings, and Registry entry.
func enterSandbox(home string) {
	config.UNINSTALLER_REGISTRY_PATH = sandboxRegistryPath(home)
	folders := map[*windows.KNOWNFOLDERID]string{
		windows.FOLDERID_Desktop:   "Desktop",
		windows.FOLDERID_Documents: "Documents",
		windows.FOLDERID_StartMenu: "StartMenu",
	}
	knownFolderPath = func(folder *windows.KNOWNFOLDERID, _ uint32) (string, error) {
		path := filepath.Join(home, folders[folder])
		return path, os.MkdirAll(path, os.FileMode(0755))
	}
	directXInstalled = func() bool { return !fileExists(filepath.Join(home, WITHOUT_DIRECTX)) }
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

// isRegistered reports whether Windows would list the game as installed.
func (s *sandbox) isRegistered() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, sandboxRegistryPath(s.home), registry.QUERY_VALUE)
	key.Close()
	return err == nil
}

// publishRuntime does nothing here: Windows runs the game without a compatibility layer.
func (r *repository) publishRuntime() {}
