package config

import "wilderzone.org/tai/internal/assets"

// The names of the installation utilities.
const CLI_NAME = "tai-cli"
const PLAY_NAME = "play"
const UNINSTALL_NAME = "uninstall"
const UPDATE_NAME = "update"
const VERIFY_NAME = "verify"

const SHORTCUT_NAME_MAIN = "tribes-ascend.desktop"
const SHORTCUT_NAME_PUG = "tribes-ascend-pugs.desktop"
const UNINSTALL_SHORTCUT_NAME = "tribes-ascend-uninstall.desktop"
const UPDATE_SHORTCUT_NAME = "tribes-ascend-update.desktop"
const VERIFY_SHORTCUT_NAME = "tribes-ascend-verify.desktop"

// The icons that are shipped with the utilities, and the names they're installed under.
const ICON_FILE = "icon.png"
const ICON_NAME = "tribes-ascend"
const UNINSTALL_ICON_FILE = "uninstall.png"
const UNINSTALL_ICON_NAME = "tribes-ascend-uninstall"
const PUGS_ICON_FILE = "pugs.png"
const PUGS_ICON_NAME = "tribes-ascend-pugs"

// The hint shown when shortcuts couldn't be created. Everything TAI writes on Linux is
// under the user's own home, so a failure is about that directory, not about permissions.
const SHORTCUTS_FAILURE_HINT = "Check that your home directory is writable."
const UTILITIES_FAILURE_HINT = "Uninstalling the game via the applications menu may not be possible."

// The compatibility runtime lives inside the installation, so that uninstalling the game
// is still "remove one directory" and so that each installation pins the runtime it was
// tested against. What it takes to *run* the game through it belongs to the play utility;
// the installer only puts it there and keeps it healthy.
const RUNTIME_DIRECTORY = "Runtime"

// The program that runs the game through the compatibility runtime, relative to RUNTIME_DIRECTORY.
const UMU_EXECUTABLE = "umu/umu-run"

// The Wine prefix that the game runs in, which is kept in the installation too.
const PREFIX_DIRECTORY = "Prefix"

// The identifier umu uses to look up per-game fixes. Tribes: Ascend's Steam application ID
// opts the standalone build into the same Proton fixes the Steam release gets. If those
// fixes ever do something the standalone build dislikes, "umu-default" turns them off.
const UMU_GAME_ID = "umu-17080"

// The location of the utilities' checksums, relative to the repository.
const UTILITIES_CHECKSUMS_SOURCE = "/installer/Installer-linux-amd64.json"

// The installation utilities package. Checksums are deliberately omitted: they're fetched
// from UTILITIES_CHECKSUMS_SOURCE. The file names are still needed so TAI can tell whether
// the utilities are already installed.
//
// These are the same utilities as on Windows, plus the icons that desktop entries can't read
// out of an executable. The desktop entries run the utilities.
var INSTALLATION_UTILITIES = assets.Asset{
	Name:        "Installation Utilities",
	Type:        assets.PREREQUISITE,
	Source:      "/installer/Installer-linux-amd64.zip",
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

// The location of the compatibility runtime's checksums, relative to the repository.
const RUNTIME_CHECKSUMS_SOURCE = "/runtime/Runtime.json"

// The compatibility runtime: a pinned Proton build and the umu launcher that drives it.
//
// This is a bespoke package rather than a manifest asset, for the same reason the DirectX 9
// redistributable is on Windows.
//
// PackedSize only scales the progress bar, and is pinned alongside Source - a stale figure
// mis-scales the bar but breaks nothing.
var COMPATIBILITY_RUNTIME = assets.Asset{
	Name:         "Compatibility Layer",
	Type:         assets.PREREQUISITE,
	Source:       "/runtime/Runtime.tar.gz",
	Destination:  "/" + RUNTIME_DIRECTORY,
	PackedSize:   533499712,
	Files: []assets.File{
		{File: UMU_EXECUTABLE},
	},
}
