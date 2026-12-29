package config

import "wilderzone.org/tai/internal/assets"

// The names of the installation utilities.
const CLI_NAME = "tai-cli.exe"
const PLAY_NAME = "play.exe"
const UNINSTALL_NAME = "uninstall.exe"
const UPDATE_NAME = "update.exe"
const VERIFY_NAME = "verify.exe"

const SHORTCUT_NAME_MAIN = "Tribes Ascend.lnk"
const SHORTCUT_NAME_PUG = "Tribes Ascend PUGs.lnk"
const UNINSTALL_SHORTCUT_NAME = "Uninstall.lnk"

// The name of the shortcuts' folder in the Start Menu.
const SHORTCUT_DIRECTORY = "Tribes Ascend"

// The icons that are shipped with the utilities.
const ICON_FILE = "icon.ico"
const PUGS_ICON_FILE = "pugs.ico"
const UNINSTALL_ICON_FILE = "uninstall.ico"

// The AppUserModelIDs of the game's shortcuts, one for each login server. The play utility
// starts the game with the ID of the shortcut it was started from, which ties the game's
// taskbar button to that shortcut.
const APP_ID_MAIN = "Wilderzone.TribesAscend"
const APP_ID_PUG = "Wilderzone.TribesAscend.PUGs"

// UNPINNABLE_APP_ID is the AppUserModelID the game is started with when there's no shortcut
// to take one from. There's no shortcut to pin in the game's place either, so its windows
// can't be pinned at all.
const UNPINNABLE_APP_ID = "Wilderzone.TribesAscend.Unpinnable"

const SHORTCUTS_FAILURE_HINT = "You may need to re-run the installer with admin permissions to create shortcuts."
const UTILITIES_FAILURE_HINT = "Uninstalling the game via the Windows Settings menu or Control Panel may not be possible."

// Where the game keeps its settings and logs, relative to the user's Documents folder.
const SETTINGS_DIRECTORY = `My Games\Tribes Ascend`

// The game's entry in the list of installed apps.
//
// The path is a variable so that tests can leave the real entry alone.
var UNINSTALLER_REGISTRY_PATH = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\Tribes Ascend`
const UNINSTALLER_ABOUT_LINK = "https://wilderzone.org/docs/ta-installer"
const UNINSTALLER_HELP_LINK = "https://wilderzone.org/docs/ta-installer"
const UNINSTALLER_UPDATES_LINK = "https://wilderzone.org/docs/ta-installer/updates"
const UNINSTALLER_PUBLISHER = "Wilderzone"

// The location of the utilities' checksums, relative to the repository. Fetched at verify
// time and hashed against the installed utilities.
const UTILITIES_CHECKSUMS_SOURCE = "/installer/Installer-windows-amd64.json"

// The installation utilities package. Checksums are deliberately omitted: they're fetched
// from UTILITIES_CHECKSUMS_SOURCE. The file names are still needed so
// installationUtilitiesAreMissing can tell whether the utilities are already installed.
var INSTALLATION_UTILITIES = assets.Asset{
	Name:        "Installation Utilities",
	Type:        assets.PREREQUISITE,
	Source:      "/installer/Installer-windows-amd64.zip",
	Destination: "/" + INSTALLATION_UTILITIES_DIRECTORY,
	Files: []assets.File{
		{File: CLI_NAME},
		{File: PLAY_NAME},
		{File: UNINSTALL_NAME},
		{File: UPDATE_NAME},
		{File: VERIFY_NAME},
		{File: ICON_FILE},
		{File: PUGS_ICON_FILE},
		{File: UNINSTALL_ICON_FILE},
	},
}

// The DirectX 9 redistributable.
var PREREQUISITES = assets.Asset{
	Name:        "Prerequisites",
	Type:        assets.PREREQUISITE,
	Source:      "/Redist.zip",
	Destination: "/Binaries/Redist",
	Files: []assets.File{
		{
			Checksum: "8c35296f330c0c4e431a7cf155013f3e4abec4a74efd68bb6bfcd76f08c46193",
			File:     "/directx_Jun2010_redist.exe",
		},
	},
}
