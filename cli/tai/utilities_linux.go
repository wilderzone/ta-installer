package main

import (
	"fmt"
	"path/filepath"

	"wilderzone.org/tai/internal/config"
)

// createUninstallShortcut writes the desktop entry that uninstalls the game. Windows lists
// an installation in Add/Remove Programs; on Linux the applications menu is the equivalent
// place to look, so the entry goes there as well as in the installation directory.
func createUninstallShortcut(root string) error {
	entry := UNINSTALL_UTILITY.entry(root, config.UNINSTALL_ICON_NAME)

	// Utilities installed before the uninstall utility existed leave the CLI to do the job.
	// It asks for confirmation and reports what it removed, so it needs a terminal to do it in.
	if !fileExists(UNINSTALL_UTILITY.path(root)) {
		cli := filepath.Join(root, config.INSTALLATION_UTILITIES_DIRECTORY, config.CLI_NAME)
		entry.Exec = fmt.Sprintf("%s uninstall --path=%s", quoteExecArgument(cli), quoteExecArgument(root))
		entry.Terminal = true
	}

	err := writeDesktopEntry(filepath.Join(root, config.UNINSTALL_SHORTCUT_NAME), entry)
	if err != nil {
		return err
	}

	applications := applicationsDirectory()
	if applications == "" {
		return fmt.Errorf("locate the applications directory")
	}
	err = writeDesktopEntry(filepath.Join(applications, config.UNINSTALL_SHORTCUT_NAME), entry)
	if err != nil {
		return err
	}

	refreshDesktopDatabase()
	return nil
}
