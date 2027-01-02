package main

import (
	"errors"
	"fmt"
	"image/png"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/files"
	"wilderzone.org/tai/internal/installation"
	"wilderzone.org/tai/internal/protocol"
)

// desktopEntry is the subset of the Desktop Entry specification TAI writes.
// See: https://specifications.freedesktop.org/desktop-entry-spec/latest/
type desktopEntry struct {
	Name       string
	Comment    string
	Exec       string
	Icon       string
	Path       string
	Categories string
	Terminal   bool
	// The window class of the program the entry starts, which ties its window to the entry
	// so the taskbar shows the entry's icon and name. Left empty for an entry that doesn't
	// start the game, so the desktop doesn't wait for a game window that never appears.
	WMClass    string
	Actions    []desktopAction
}

// desktopAction is an additional action an entry offers, eg when it is right-clicked in the applications menu or the dock.
type desktopAction struct {
	ID   string
	Name string
	Exec string
}

// installationUtility describes how the desktop offers one of the installation utilities.
type installationUtility struct {
	file     string // In the utilities directory.
	shortcut string // The file name of its entry in the installation directory.
	name     string
	action   string // The name of the game entry's action that runs it.
	comment  string
}

var VERIFY_UTILITY = installationUtility{config.VERIFY_NAME, config.VERIFY_SHORTCUT_NAME, "Verify " + config.PRODUCT_NAME, "Verify Files", "Check the game's files, and repair any that are damaged."}
var UPDATE_UTILITY = installationUtility{config.UPDATE_NAME, config.UPDATE_SHORTCUT_NAME, "Update " + config.PRODUCT_NAME, "Check for Updates", "Update the game to the latest version."}
var UNINSTALL_UTILITY = installationUtility{config.UNINSTALL_NAME, config.UNINSTALL_SHORTCUT_NAME, "Uninstall " + config.PRODUCT_NAME, "Uninstall", "Remove " + config.PRODUCT_NAME + " and its compatibility layer."}

// UTILITY_ACTIONS are the installation utilities that the game's entry offers as actions.
var UTILITY_ACTIONS = []installationUtility{VERIFY_UTILITY, UPDATE_UTILITY, UNINSTALL_UTILITY}

// path returns where the utility is installed.
func (u installationUtility) path(root string) string {
	return filepath.Join(root, config.INSTALLATION_UTILITIES_DIRECTORY, u.file)
}

// entry describes a desktop entry that runs the utility.
func (u installationUtility) entry(root string, icon string) desktopEntry {
	return desktopEntry{
		Name:       u.name,
		Comment:    u.comment,
		Exec:       quoteExecArgument(u.path(root)),
		Icon:       icon,
		Categories: "Game;",
		Terminal:   false,
	}
}

// dataDirectory returns the XDG base directory for user-specific data files.
func dataDirectory() string {
	if data := os.Getenv("XDG_DATA_HOME"); data != "" {
		return data
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share")
}

// applicationsDirectory returns the directory desktop entries are read from for the applications menu.
func applicationsDirectory() string {
	data := dataDirectory()
	if data == "" {
		return ""
	}
	return filepath.Join(data, "applications")
}

// desktopDirectory returns the user's desktop. The location is configurable and localised,
// so xdg-user-dir is asked first; ~/Desktop is only a fallback for systems without
// xdg-user-dirs installed.
func desktopDirectory() string {
	output, err := exec.Command("xdg-user-dir", "DESKTOP").Output()
	if err == nil {
		path := strings.TrimSpace(string(output))
		// xdg-user-dir echoes $HOME back when the directory isn't configured.
		if path != "" && path != os.Getenv("HOME") {
			return path
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Desktop")
}

// escapeDesktopValue escapes a string for use as a desktop entry value. Backslash is the
// escape character in the file format itself, so a literal one has to be doubled.
func escapeDesktopValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	value = strings.ReplaceAll(value, "\t", `\t`)
	value = strings.ReplaceAll(value, "\r", `\r`)
	return value
}

// quoteExecArgument quotes a single argument of an Exec value. Exec is a command line, not
// a path, so an argument containing a space (which the default install path does) has to be
// quoted or it would be read as two arguments. Within the quotes the spec reserves
// backslash, backtick, dollar and double-quote, each escaped with a backslash - and since
// those backslashes are themselves part of a desktop entry value, escapeDesktopValue
// doubles them again afterwards.
func quoteExecArgument(argument string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`)
	return `"` + replacer.Replace(argument) + `"`
}

// writeDesktopEntry writes a desktop entry, replacing any existing one. The file is made
// executable so it can be launched from outside the applications directory.
func writeDesktopEntry(path string, entry desktopEntry) error {
	var file strings.Builder
	file.WriteString("[Desktop Entry]\n")
	file.WriteString("Type=Application\n")
	file.WriteString("Version=1.0\n")
	fmt.Fprintf(&file, "Name=%s\n", escapeDesktopValue(entry.Name))
	if entry.Comment != "" {
		fmt.Fprintf(&file, "Comment=%s\n", escapeDesktopValue(entry.Comment))
	}
	fmt.Fprintf(&file, "Exec=%s\n", escapeDesktopValue(entry.Exec))
	if entry.Icon != "" {
		fmt.Fprintf(&file, "Icon=%s\n", escapeDesktopValue(entry.Icon))
	}
	if entry.Path != "" {
		fmt.Fprintf(&file, "Path=%s\n", escapeDesktopValue(entry.Path))
	}
	if entry.Categories != "" {
		fmt.Fprintf(&file, "Categories=%s\n", escapeDesktopValue(entry.Categories))
	}
	fmt.Fprintf(&file, "Terminal=%t\n", entry.Terminal)
	file.WriteString("StartupNotify=true\n")
	if entry.WMClass != "" {
		fmt.Fprintf(&file, "StartupWMClass=%s\n", escapeDesktopValue(entry.WMClass))
	}
	if len(entry.Actions) != 0 {
		file.WriteString("Actions=")
		for _, action := range entry.Actions {
			fmt.Fprintf(&file, "%s;", action.ID)
		}
		file.WriteString("\n")
	}
	// Each action is a group of its own, after the main one.
	for _, action := range entry.Actions {
		fmt.Fprintf(&file, "\n[Desktop Action %s]\n", action.ID)
		fmt.Fprintf(&file, "Name=%s\n", escapeDesktopValue(action.Name))
		fmt.Fprintf(&file, "Exec=%s\n", escapeDesktopValue(action.Exec))
	}

	err := os.MkdirAll(filepath.Dir(path), os.FileMode(0755))
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(file.String()), os.FileMode(0755))
}

// The sizes the hicolor theme indexes. A directory outside this set doesn't appear in the
// theme's index, and an icon filed there is simply never found.
var ICON_SIZES = [...]int{16, 22, 24, 32, 36, 48, 64, 72, 96, 128, 192, 256, 512}

// iconSizeDirectory returns the hicolor directory an icon of the given dimensions belongs in.
//
// Themes are indexed by directory, not by inspecting the images, so the directory is a claim
// about the icon's size. It snaps down to the nearest indexed size rather than up, because
// claiming an icon is larger than it is gets it chosen for contexts it can't fill, and shows
// up as a blurry upscale.
func iconSizeDirectory(width int, height int) string {
	// The larger edge decides: a non-square icon still has to fit the box it's given.
	size := max(width, height)
	chosen := ICON_SIZES[0]
	for _, candidate := range ICON_SIZES {
		if candidate <= size {
			chosen = candidate
		}
	}
	return fmt.Sprintf("%dx%d", chosen, chosen)
}

// removeInstalledIcon deletes an icon from every size directory it could be in. Which one
// was used depends on the dimensions of the icon that shipped, and those can change between
// releases, so a stale copy in another directory could otherwise outrank the current one.
func removeInstalledIcon(data string, name string) {
	for _, size := range ICON_SIZES {
		_ = os.Remove(filepath.Join(data, "icons", "hicolor", fmt.Sprintf("%dx%d", size, size), "apps", name + ".png"))
	}
}

// removeInstalledIcons deletes every icon TAI installs, from wherever it landed.
func removeInstalledIcons(data string) {
	for _, name := range []string{config.ICON_NAME, config.UNINSTALL_ICON_NAME, config.PUGS_ICON_NAME} {
		removeInstalledIcon(data, name)
	}
}

// installedIcons are the names to reference the installed icons by. A name is empty when its
// icon couldn't be installed, and an entry given an empty name simply goes without.
type installedIcons struct {
	game      string
	uninstall string
	pugs      string
}

// installIcons copies the icons shipped with the utilities into the user's icon theme and
// reports the names to reference them by. Each icon is installed on its own, so utilities
// from before an icon existed still provide the others; an installation whose utilities
// failed to download has none to install at all.
func installIcons(root string) installedIcons {
	data := dataDirectory()
	if data == "" {
		return installedIcons{}
	}
	return installedIcons{
		game:      installIcon(root, data, config.ICON_FILE, config.ICON_NAME),
		uninstall: installIcon(root, data, config.UNINSTALL_ICON_FILE, config.UNINSTALL_ICON_NAME),
		pugs:      installIcon(root, data, config.PUGS_ICON_FILE, config.PUGS_ICON_NAME),
	}
}

// installIcon copies one icon from the utilities directory into the user's icon theme, and
// reports the name to reference it by - or an empty name if it couldn't be installed. A
// previously installed copy is only removed once there's a replacement for it.
func installIcon(root string, data string, file string, name string) string {
	source := filepath.Join(root, config.INSTALLATION_UTILITIES_DIRECTORY, file)
	opened, err := os.Open(source)
	if err != nil {
		return ""
	}
	// Only the header is read, so the size of the image doesn't matter here.
	header, err := png.DecodeConfig(opened)
	opened.Close()
	if err != nil {
		return ""
	}

	removeInstalledIcon(data, name)
	target := filepath.Join(data, "icons", "hicolor", iconSizeDirectory(header.Width, header.Height), "apps", name + ".png")
	if err := os.MkdirAll(filepath.Dir(target), os.FileMode(0755)); err != nil {
		return ""
	}
	if err := files.Replace(source, target, os.FileMode(0755)); err != nil {
		return ""
	}
	return name
}

// refreshDesktopDatabase asks the desktop environment to re-read the applications
// directory. Most environments notice the change by themselves, so this is best-effort and
// its absence is not an error.
func refreshDesktopDatabase() {
	applications := applicationsDirectory()
	if applications == "" {
		return
	}
	_ = exec.Command("update-desktop-database", applications).Run()
}

// gameEntry describes the desktop entry that launches the game. Launching goes through the
// play utility rather than the game's executable directly, to account for the Linux
// compatibility layer.
func gameEntry(root string, icon string) desktopEntry {
	launcher := filepath.Join(root, config.INSTALLATION_UTILITIES_DIRECTORY, config.PLAY_NAME)
	return desktopEntry{
		Name:       config.PRODUCT_NAME,
		Comment:    config.SHORTCUT_DESCRIPTION,
		Exec:       quoteExecArgument(launcher),
		Icon:       icon,
		Path:       installation.BinariesDirectory(root),
		Categories: "Game;ActionGame;",
		Terminal:   false,
		// Ties the game's window to this entry, so the taskbar shows its icon and name
		// rather than a generic Wine one.
		WMClass:    config.GAME_BINARY_NAME,
		Actions:    utilityActions(root),
	}
}

// pugEntry describes the desktop entry that launches the game on the PUG login server. It is
// the game's entry with the server added to the play utility's command line; without it, the
// play utility chooses the server itself.
func pugEntry(root string, icon string) desktopEntry {
	entry := gameEntry(root, icon)
	entry.Name = config.PRODUCT_NAME + " PUGs"
	entry.Exec += " " + quoteExecArgument("-hostx=" + config.LOGIN_SERVER_PUG)
	return entry
}

// utilityActions returns the game entry's actions, which run the installation utilities, so
// they're a right-click away wherever the game's entry is. An action is only offered for a
// utility that is actually installed.
func utilityActions(root string) []desktopAction {
	actions := []desktopAction{}
	for _, utility := range UTILITY_ACTIONS {
		if !fileExists(utility.path(root)) {
			continue
		}
		actions = append(actions, desktopAction{ID: utility.file, Name: utility.action, Exec: quoteExecArgument(utility.path(root))})
	}
	return actions
}

// writeGameEntries writes the game's desktop entries into a directory: one for each login server.
func writeGameEntries(directory string, game desktopEntry, pugs desktopEntry) error {
	err := writeDesktopEntry(filepath.Join(directory, config.SHORTCUT_NAME_MAIN), game)
	if err != nil {
		return err
	}
	return writeDesktopEntry(filepath.Join(directory, config.SHORTCUT_NAME_PUG), pugs)
}

// createShortcuts creates desktop entries that launch the game, one for each login server.
// They're placed in the game's install directory and the applications menu, and on the
// user's desktop if desired.
//
// They run the play utility rather than the game directly, so that a shortcut written by an
// older installation keeps working if the game's launch mechanism is ever changed.
func createShortcuts(console *Console, root string, includeDesktopShortcuts bool) error {
	if !fileExists(filepath.Join(root, config.INSTALLATION_UTILITIES_DIRECTORY, config.PLAY_NAME)) {
		return fmt.Errorf("create shortcuts: the play utility is missing")
	}

	icons := installIcons(root)
	icon := icons.game
	entry := gameEntry(root, icon)
	// Utilities from before the PUGs icon existed don't have it; the game's icon will do.
	pugsIcon := icons.pugs
	if pugsIcon == "" {
		pugsIcon = icon
	}
	// An alternate entry for the PUG login server.
	pugs := pugEntry(root, pugsIcon)

	// Create entries in the installation directory for convenience.
	err := writeGameEntries(root, entry, pugs)
	if err != nil {
		return fmt.Errorf("create installation directory shortcut: %w", err)
	}
	// A file manager may refuse to run the utilities themselves, but it will open an entry.
	// The uninstall entry is createUninstallShortcut's, since it goes in the menu as well.
	for _, utility := range []installationUtility{VERIFY_UTILITY, UPDATE_UTILITY} {
		if !fileExists(utility.path(root)) {
			continue
		}
		err := writeDesktopEntry(filepath.Join(root, utility.shortcut), utility.entry(root, icon))
		if err != nil {
			return fmt.Errorf("create installation directory shortcut: %w", err)
		}
	}

	// Create entries in the applications menu. They're created whether or not the user wants
	// them on the desktop, since the menu is where the desktop expects to find an installed game.
	applications := applicationsDirectory()
	if applications == "" {
		return fmt.Errorf("create applications menu shortcut: no home directory")
	}
	err = writeGameEntries(applications, entry, pugs)
	if err != nil {
		return fmt.Errorf("create applications menu shortcut: %w", err)
	}
	refreshDesktopDatabase()

	if includeDesktopShortcuts {
		// Create entries on the desktop.
		desktop := desktopDirectory()
		if desktop == "" {
			return fmt.Errorf("create desktop shortcut: no home directory")
		}
		err = writeGameEntries(desktop, entry, pugs)
		if err != nil {
			return fmt.Errorf("create desktop shortcut: %w", err)
		}
	}

	console.Log(protocol.SHORTCUTS_SUCCESS)
	return nil
}

// removeShortcuts deletes the desktop entries created by createShortcuts, along with the
// uninstall entry and the installed icon. It is best-effort: entries that are already gone
// are ignored, and it returns the first real error so the caller can warn without aborting
// the uninstall.
func removeShortcuts(root string) error {
	var firstErr error
	remove := func(path string) {
		if path == "" {
			return
		}
		err := os.Remove(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) && firstErr == nil {
			firstErr = err
		}
	}

	// The in-directory entries (may already be gone if the directory was cleared).
	remove(filepath.Join(root, config.SHORTCUT_NAME_MAIN))
	remove(filepath.Join(root, config.SHORTCUT_NAME_PUG))
	remove(filepath.Join(root, config.UNINSTALL_SHORTCUT_NAME))
	remove(filepath.Join(root, config.UPDATE_SHORTCUT_NAME))
	remove(filepath.Join(root, config.VERIFY_SHORTCUT_NAME))

	// The applications menu entries.
	if applications := applicationsDirectory(); applications != "" {
		remove(filepath.Join(applications, config.SHORTCUT_NAME_MAIN))
		remove(filepath.Join(applications, config.SHORTCUT_NAME_PUG))
		remove(filepath.Join(applications, config.UNINSTALL_SHORTCUT_NAME))
	} else if firstErr == nil {
		firstErr = fmt.Errorf("locate the applications directory")
	}

	// The desktop entries.
	if desktop := desktopDirectory(); desktop != "" {
		remove(filepath.Join(desktop, config.SHORTCUT_NAME_MAIN))
		remove(filepath.Join(desktop, config.SHORTCUT_NAME_PUG))
	} else if firstErr == nil {
		firstErr = fmt.Errorf("locate the desktop directory")
	}

	// The installed icon, from whichever size directory it landed in.
	if data := dataDirectory(); data != "" {
		removeInstalledIcons(data)
	}

	refreshDesktopDatabase()
	return firstErr
}
