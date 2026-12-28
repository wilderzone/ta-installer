package main

const CLI_NAME = "tai-cli.exe"
const PLAY_NAME = "play.exe"
const SHORTCUT_NAME_MAIN = "Tribes Ascend.lnk"
const SHORTCUT_NAME_PUG = "Tribes Ascend PUGs.lnk"
const UNINSTALL_SHORTCUT_NAME = "Uninstall.lnk"

// Where the game keeps its settings and logs, relative to the user's Documents folder.
const SETTINGS_DIRECTORY = `My Games\Tribes Ascend`

// The AppUserModelIDs of the game's shortcuts, one for each login server. The play utility
// starts the game with the ID of the shortcut it was started from, which ties the game's
// taskbar button to that shortcut.
const APP_ID_MAIN = "Wilderzone.TribesAscend"
const APP_ID_PUG = "Wilderzone.TribesAscend.PUGs"
const ICON_FILE = "icon.ico"
const PUGS_ICON_FILE = "pugs.ico"
const UNINSTALL_ICON_FILE = "uninstall.ico"
const SHORTCUTS_FAILURE_HINT = "You may need to re-run the installer with admin permissions to create shortcuts."
const UTILITIES_FAILURE_HINT = "Uninstalling the game via the Windows Settings menu or Control Panel may not be possible."

// This is only a variable so that the tests can leave the real entry alone.
var UNINSTALLER_REGISTRY_PATH = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\Tribes Ascend`

// The location of the utilities' checksums, relative to the repository. Fetched at verify
// time and hashed against the installed utilities.
const UTILITIES_CHECKSUMS_SOURCE = "/installer/Installer-windows-amd64.json"

// The installation utilities package. Checksums are deliberately omitted: they're fetched
// from UTILITIES_CHECKSUMS_SOURCE. The file names are still needed so
// installationUtilitiesAreMissing can tell whether the utilities are already installed.
var INSTALLATION_UTILITIES = Asset{
	Name:        "Installation Utilities",
	Type:        "prerequisite",
	Source:      "/installer/Installer-windows-amd64.zip",
	Destination: "/Installer",
	Files: []File{
		{File: CLI_NAME},
		{File: PLAY_NAME},
		{File: "uninstall.exe"},
		{File: "update.exe"},
		{File: "verify.exe"},
		{File: ICON_FILE},
		{File: PUGS_ICON_FILE},
		{File: UNINSTALL_ICON_FILE},
	},
}
