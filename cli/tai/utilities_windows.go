package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jxeng/shortcut"
	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/files"
	"wilderzone.org/tai/internal/winshell"
)

// replaceInPlace overwrites the file at targetPath with the one at stagedPath. Opening the
// target for writing fails with a sharing violation on a running executable - exactly how a
// locked utility is detected, so the caller can defer those to scheduleUtilitiesReplace.
func replaceInPlace(stagedPath string, targetPath string) error {
	return files.Copy(stagedPath, targetPath, os.FileMode(0666))
}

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

// scheduleUtilitiesReplace launches a detached batch script that copies the freshly staged
// files over the locked ones once this process exits and releases them, then removes the
// staging directory and deletes itself. It mirrors the uninstaller's deferred cleanup.
func scheduleUtilitiesReplace(staging string, installer string, files []string) {
	source := filepath.Join(staging, config.INSTALLATION_UTILITIES_DIRECTORY)
	lines := []string{":retry", "set FAILED="}
	for _, name := range files {
		lines = append(lines, fmt.Sprintf(`copy /y "%s" "%s" >nul 2>&1 || set FAILED=1`, filepath.Join(source, name), filepath.Join(installer, name)))
	}
	lines = append(lines,
		"if defined FAILED (",
		"ping 127.0.0.1 -n 2 >nul",
		"goto retry",
		")",
		fmt.Sprintf(`rmdir /s /q "%s" >nul 2>&1`, staging),
	)
	_ = winshell.RunScript("tai-utilities-repair", lines...)
}
