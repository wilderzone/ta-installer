package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows/registry"
	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/installation"
)

// addUninstallerToRegistry creates a registry entry for TA under the Windows "Uninstall" key.
// This allows the game to be uninstalled by Windows (eg, via the Control Panel).
// This function should be called whenever the game is updated/modified to keep the "InstallDate" accurate.
// See: https://learn.microsoft.com/en-gb/windows/win32/msi/uninstall-registry-key
func addUninstallerToRegistry(root string, gameVersion uint32, refreshInstallDate bool) error {
	rootKey := registry.CURRENT_USER

	key, _, err := registry.CreateKey(rootKey, config.UNINSTALLER_REGISTRY_PATH, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	defer key.Close()

	executable := filepath.Join(installation.BinariesDirectory(root), config.GAME_BINARY_NAME)
	// This is a command line, not a path, so the executable has to be quoted: the default
	// installation directory contains a space, and unquoted it would be read as the command
	// "C:\ProgramData\Tribes" with "Ascend\Installer\uninstall.exe" as an argument.
	uninstall := `"` + filepath.Join(root, config.INSTALLATION_UTILITIES_DIRECTORY, config.UNINSTALL_NAME) + `"`

	values := map[string]string{
		"DisplayIcon":          bundledIcon(root, config.ICON_FILE, executable),
		"DisplayName":          config.PRODUCT_NAME,
		"DisplayVersion":       fmt.Sprintf("%s.%d", config.VERSION, gameVersion),
		"HelpLink":             config.UNINSTALLER_HELP_LINK,
		"InstallLocation":      root,
		"Publisher":            config.UNINSTALLER_PUBLISHER,
		"QuietUninstallString": uninstall + " -s",
		"UninstallString":      uninstall,
		"URLInfoAbout":         config.UNINSTALLER_ABOUT_LINK,
		"URLUpdateInfo":        config.UNINSTALLER_UPDATES_LINK,
	}

	// The install date should be updated whenever the game installation
	// is updated/modified, not just when initially installed.
	if refreshInstallDate {
		values["InstallDate"] = time.Now().Format("20060102")
	}

	for name, value := range values {
		err := key.SetStringValue(name, value)
		if err != nil {
			return err
		}
	}

	bytes, err := directorySize(root)
	// The "EstimatedSize" field is not crucial, so if the directory size check fails just skip this value.
	if err == nil {
		size := uint32(bytes / 1024) // Convert bytes to KB.
		err = key.SetDWordValue("EstimatedSize", size)
		if err != nil {
			return err
		}
	}

	return nil
}

// directorySize computes the total size of a directory in bytes.
func directorySize(path string) (int64, error) {
	var size int64

	err := filepath.WalkDir(path, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// Skip directories, since their entry size doesn't reflect content size.
		if !entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				return err
			}
			size += info.Size()
		}
		return nil
	})

	return size, err
}

// removeUninstallerFromRegistry removes the registry entry for TA from the Windows "Uninstall" key.
func removeUninstallerFromRegistry() error {
	rootKey := registry.CURRENT_USER

	err := registry.DeleteKey(rootKey, config.UNINSTALLER_REGISTRY_PATH)
	if err != nil {
		return err
	}

	return nil
}
