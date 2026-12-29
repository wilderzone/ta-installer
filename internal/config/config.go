// Package config holds the values that are most likely to need changing: names, locations, servers, limits, etc.
// Platform dependent values are in config_linux.go and config_windows.go.
//
// A value that can't sensibly be changed without the code around it (eg, a constant from the
// Windows API, or the format of a file name) is kept with that code instead.
package config

import (
	"time"

	"wilderzone.org/tai/internal/assets"
)

const PRODUCT_NAME = "Tribes: Ascend"
const VERSION = "0.3.0"

// The official CDN. This is a variable so that tests can overwrite it.
var DEFAULT_REPO = "https://cdn.wilderzone.org/ta/game"

// The address of the Community login server (18.197.240.229).
const DEFAULT_LOGIN_SERVER = "ta.kfk4ever.com"
const LOGIN_SERVER_PUG = "ta.dodgesdomain.com"

// The names of files and directories in an installation.
const GAME_BINARY_NAME = "TribesAscend.exe"
const INSTALLATION_UTILITIES_DIRECTORY = "Installer"
const LOGS_DIRECTORY = "Logs"
const MANIFEST_NAME = "manifest.json"
const TEMP_DIRECTORY = "Temp"

// The installation utilities package. Checksums are deliberately omitted: they're fetched
// from UTILITIES_CHECKSUMS_SOURCE. The file names are still needed so TAI can tell whether
// the utilities are already installed.
var INSTALLATION_UTILITIES = assets.Asset{
	Name:        "Installation Utilities",
	Type:        assets.PREREQUISITE,
	Source:      UTILITIES_SOURCE,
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

const SHORTCUT_DESCRIPTION = "Play Tribes: Ascend"

// Maximum number of assets to process concurrently. Downloads are network-bound
// (kept modest to avoid hammering the CDN); verification is disk/CPU-bound.
const DOWNLOAD_CONCURRENCY = 4
const VERIFY_CONCURRENCY = 4

// How many log files are kept for each of the installation utilities.
const MAX_LOG_FILE_COUNT = 3

// UPDATE_CHECK_TIMEOUT is how long the update check can hold up the game. A slow or missing
// connection shouldn't stop anyone playing.
const UPDATE_CHECK_TIMEOUT = 10 * time.Second

// TAMODS_ASSET is the name of the manifest asset that installs TAMods.
const TAMODS_ASSET = "TA Mods"

// TAMODS_DLL is the build of TAMods that's loaded, from the TAMods asset's destination.
const TAMODS_DLL = "TAMods.dll"

// TAMODS_CONFIG_ASSETS are the assets that TAMods reads from its config directory rather than from
// the installation, each with the subdirectory of the config directory it belongs in.
var TAMODS_CONFIG_ASSETS = map[string]string{
	"Ubermenu": "",
	"Routes":   "routes",
}
