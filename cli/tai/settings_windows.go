package main

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/protocol"
)

// removeSettings removes the folder the game keeps its settings and logs in. The game creates
// it in the user's Documents folder, outside the installation, so removing the installation
// leaves it behind. Every copy of the game on this user account shares it.
//
// Like removing the shortcuts, this is best-effort: a failure is reported, but doesn't fail the uninstall.
func removeSettings(console *Console) {
	directory, err := settingsDirectory()
	if err != nil {
		console.Log(protocol.SETTINGS_REMOVE_FAILURE, filepath.Join("Documents", config.SETTINGS_DIRECTORY))
		console.Detail("find the settings", err)
		return
	}
	err = os.RemoveAll(directory)
	if err != nil {
		console.Log(protocol.SETTINGS_REMOVE_FAILURE, directory)
		console.Detail("remove settings", err)
	}
}

// settingsDirectory returns the location of the game's settings. The Documents folder can be
// moved (eg, into OneDrive), so its location is retrieved from Windows rather than assumed.
func settingsDirectory() (string, error) {
	documents, err := knownFolderPath(windows.FOLDERID_Documents, windows.KF_FLAG_DEFAULT)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(documents) {
		return "", fmt.Errorf("the Documents folder's location %q isn't an absolute path", documents)
	}
	return filepath.Join(documents, config.SETTINGS_DIRECTORY), nil
}
