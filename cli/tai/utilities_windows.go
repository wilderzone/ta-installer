package main

import (
	"path/filepath"

	"github.com/jxeng/shortcut"
	"wilderzone.org/tai/internal/config"
)

func createUninstallShortcut(root string) error {
	cwd := filepath.Join(root, config.INSTALLATION_UTILITIES_DIRECTORY)
	target := filepath.Join(cwd, config.UNINSTALL_NAME)
	path := filepath.Join(root, config.UNINSTALL_SHORTCUT_NAME)

	sc := shortcut.Shortcut{
		ShortcutPath:     path,
		Target:           target,
		IconLocation:     bundledIcon(root, config.UNINSTALL_ICON_FILE, "%SystemRoot%\\System32\\SHELL32.dll,2"),
		Arguments:        "",
		Description:      "Uninstall Tribes: Ascend",
		Hotkey:           "",
		WindowStyle:      "1",
		WorkingDirectory: cwd,
	}

	err := createShortcut(sc, "")
	if err != nil {
		return err
	}

	return nil
}
