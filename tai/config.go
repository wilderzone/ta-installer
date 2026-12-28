package main

// The official CDN. This is only a variable so that the tests can stand in for it.
var DEFAULT_REPO = "https://cdn.wilderzone.org/ta/game"

const GAME_BINARY_NAME = "TribesAscend.exe"
const LOGIN_SERVER_COMMUNITY = "ta.kfk4ever.com"
const LOGIN_SERVER_PUG = "ta.dodgesdomain.com"
const PRODUCT_NAME = "Tribes: Ascend"
const SHORTCUT_DESCRIPTION = "Play Tribes: Ascend"
const SHORTCUT_DIRECTORY = "Tribes Ascend"
const INSTALLATION_UTILITIES_DIRECTORY = "Installer"
const LOGS_DIRECTORY = "Logs"
const TEMP_DIRECTORY = "Temp"
const UNINSTALLER_ABOUT_LINK = "https://wilderzone.org/docs/ta-installer"
const UNINSTALLER_HELP_LINK = "https://wilderzone.org/docs/ta-installer"
const UNINSTALLER_UPDATES_LINK = "https://wilderzone.org/docs/ta-installer/updates"
const UNINSTALLER_PUBLISHER = "Wilderzone"
const VERSION = "0.3.0"

// Maximum number of assets to process concurrently. Downloads are network-bound
// (kept modest to avoid hammering the CDN); verification is disk/CPU-bound.
const DOWNLOAD_CONCURRENCY = 4
const VERIFY_CONCURRENCY = 4

var PREREQUISITES = Asset{
	Name:        "Prerequisites",
	Type:        "prerequisite",
	Source:      "/Redist.zip",
	Destination: "/Binaries/Redist",
	Files: []File{
		{
			Checksum: "8c35296f330c0c4e431a7cf155013f3e4abec4a74efd68bb6bfcd76f08c46193",
			File:     "/directx_Jun2010_redist.exe",
		},
	},
}
