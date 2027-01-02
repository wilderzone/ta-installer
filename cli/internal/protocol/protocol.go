// Package protocol defines how the CLI communicates with the programs that run it, such as the
// GUI and the installation utilities.
package protocol

import (
	"fmt"

	"wilderzone.org/tai/internal/config"
)

// CANCEL_COMMAND can be written to the CLI's standard input to ask it to stop at its next safe point.
const CANCEL_COMMAND = "cancel"

// Line is a line of the CLI's machine-readable output.
type Line struct {
	Index   int    `json:"index,omitempty"`
	Total   int    `json:"total,omitempty"`
	// Set on the lines a measured download reports itself with: the bytes received so
	// far, the bytes expected in total, and the smoothed transfer rate per second.
	Bytes   uint64 `json:"bytes,omitempty"`
	Size    uint64 `json:"size,omitempty"`
	Rate    uint64 `json:"rate,omitempty"`
	Message string `json:"message"`
	Type    string `json:"type"`
}

// The lines that the CLI can report. Any details are added to the end of the message.
//
// The GUI checks for some of these types as well, so if one is renamed, update gui/src/tai.ts.
var (
	ASSET_CREATED             = Line{Type: "ASSET_CREATED", Message: ""}
	ASSETS_ARE_DAMAGED        = Line{Type: "ASSETS_ARE_DAMAGED", Message: ""}
	CHECKING_ASSETS           = Line{Type: "CHECKING_ASSETS", Message: "Checking assets..."}
	CHECKING_FOR_UPDATES      = Line{Type: "CHECKING_FOR_UPDATES", Message: "Checking for updates..."}
	DOWNLOAD_COMPLETE         = Line{Type: "DOWNLOAD_COMPLETE", Message: ""}
	DOWNLOAD_PROGRESS         = Line{Type: "DOWNLOAD_PROGRESS", Message: ""}
	DOWNLOAD_STARTED          = Line{Type: "DOWNLOAD_STARTED", Message: ""}
	DOWNLOADING_MANIFEST      = Line{Type: "DOWNLOADING_MANIFEST", Message: "Downloading manifest from:"}
	FREE_SPACE                = Line{Type: "FREE_SPACE", Message: ""}
	INSTALL_FAILURE           = Line{Type: "INSTALL_FAILURE", Message: "Installation failed."}
	INSTALL_FOUND             = Line{Type: "INSTALL_FOUND", Message: "Installation found."}
	INSTALL_INTERRUPTED       = Line{Type: "INSTALL_INTERRUPTED", Message: "Installation interrupted. Run \"install\" or \"verify\" again to finish installing."}
	INSTALL_NOT_FOUND         = Line{Type: "INSTALL_NOT_FOUND", Message: "Installation not found."}
	INSTALL_PARTIAL           = Line{Type: "INSTALL_PARTIAL", Message: "Partially installed. You may need to run the \"verify\" command."}
	INSTALL_SUCCESS           = Line{Type: "INSTALL_SUCCESS", Message: "Installed."}
	INSTALL_UP_TO_DATE        = Line{Type: "INSTALL_UP_TO_DATE", Message: ""}
	INSTALL_VERIFIED          = Line{Type: "INSTALL_VERIFIED", Message: "Installation verified."}
	INSTALLING                = Line{Type: "INSTALLING", Message: "Installing..."}
	INSTALLING_DEPENDENCIES   = Line{Type: "INSTALLING_DEPENDENCIES", Message: "Also installing required assets:"}
	INSUFFICIENT_SPACE        = Line{Type: "INSUFFICIENT_SPACE", Message: "There may not be enough free space."}
	INTERRUPTED               = Line{Type: "INTERRUPTED", Message: "Interrupted."}
	MANIFEST_CONTENTS         = Line{Type: "MANIFEST_CONTENTS", Message: ""}
	MANIFEST_CREATED          = Line{Type: "MANIFEST_CREATED", Message: ""}
	MANIFEST_UNREADABLE       = Line{Type: "MANIFEST_UNREADABLE", Message: ""}
	PATCHING_ASSETS           = Line{Type: "PATCHING_ASSETS", Message: "Patching assets..."}
	PREREQUISITES_DOWNLOADING = Line{Type: "PREREQUISITES_DOWNLOADING", Message: "Downloading DirectX 9..."}
	PREREQUISITES_INSTALLING  = Line{Type: "PREREQUISITES_INSTALLING", Message: "Installing DirectX 9..."}
	PREREQUISITES_REQUIRED    = Line{Type: "PREREQUISITES_REQUIRED", Message: "DirectX 9 needs to be installed before continuing."}
	PROMPT_PROCEED            = Line{Type: "PROMPT_PROCEED", Message: "Proceed? [y/N] "}
	PROMPT_UNINSTALL_ANYWAY   = Line{Type: "PROMPT_UNINSTALL_ANYWAY", Message: "Remove all files in this folder anyway? [y/N] "}
	READING_LOCAL_MANIFEST    = Line{Type: "READING_LOCAL_MANIFEST", Message: "Reading local manifest from:"}
	READING_MANIFEST_FAILED   = Line{Type: "READING_MANIFEST_FAILED", Message: "Failed to read manifest:"}
	REDOWNLOADING             = Line{Type: "REDOWNLOADING", Message: "Redownloading..."}
	REPO_FOUND                = Line{Type: "REPO_FOUND", Message: "Repository found."}
	REPO_NOT_FOUND            = Line{Type: "REPO_NOT_FOUND", Message: "Repository not found."}
	RUNTIME_CHECK_FAILED      = Line{Type: "RUNTIME_CHECK_FAILED", Message: "The compatibility layer may not run on this system:"}
	RUNTIME_CHECK_SKIPPED     = Line{Type: "RUNTIME_CHECK_SKIPPED", Message: "Couldn't check the compatibility layer:"}
	RUNTIME_DAMAGED           = Line{Type: "RUNTIME_DAMAGED", Message: "The compatibility layer is damaged:"}
	RUNTIME_DOWNLOADING       = Line{Type: "RUNTIME_DOWNLOADING", Message: "Downloading the compatibility layer..."}
	RUNTIME_DRIVERS_HINT      = Line{Type: "RUNTIME_DRIVERS_HINT", Message: fmt.Sprintf("%s is a 32-bit program, so it needs 32-bit drivers for your graphics card. Install them with:", config.PRODUCT_NAME)}
	RUNTIME_MISSING           = Line{Type: "RUNTIME_MISSING", Message: "The compatibility layer is missing."}
	RUNTIME_PREPARE_FAILED    = Line{Type: "RUNTIME_PREPARE_FAILED", Message: "Couldn't prepare the compatibility layer. It will be prepared the first time the game is started."}
	RUNTIME_PREPARING         = Line{Type: "RUNTIME_PREPARING", Message: "Preparing the compatibility layer..."}
	RUNTIME_READY             = Line{Type: "RUNTIME_READY", Message: "Compatibility layer ready."}
	RUNTIME_REPAIRED          = Line{Type: "RUNTIME_REPAIRED", Message: "Restored the compatibility layer."}
	RUNTIME_VERIFIED          = Line{Type: "RUNTIME_VERIFIED", Message: "Compatibility layer verified."}
	SETTINGS_REMOVE_FAILURE   = Line{Type: "SETTINGS_REMOVE_FAILURE", Message: "Failed to remove the game's settings. You may need to delete this folder manually:"}
	SHORTCUTS_FAILURE         = Line{Type: "SHORTCUTS_FAILURE", Message: "Failed to create shortcuts. " + config.SHORTCUTS_FAILURE_HINT}
	SHORTCUTS_SUCCESS         = Line{Type: "SHORTCUTS_SUCCESS", Message: "Created shortcuts."}
	SHORTCUTS_REMOVE_FAILURE  = Line{Type: "SHORTCUTS_REMOVE_FAILURE", Message: "Failed to remove some shortcuts. You may need to delete them manually."}
	UNINSTALL_DEPENDENTS      = Line{Type: "UNINSTALL_DEPENDENTS", Message: "Uninstalling the selected assets will also remove these assets:"}
	UNINSTALL_EVERYTHING      = Line{Type: "UNINSTALL_EVERYTHING", Message: fmt.Sprintf("Are you sure you want to uninstall %s?", config.PRODUCT_NAME)}
	UNINSTALL_FAILURE         = Line{Type: "UNINSTALL_FAILURE", Message: "Failed to uninstall."}
	UNINSTALL_INTERRUPTED     = Line{Type: "UNINSTALL_INTERRUPTED", Message: "Uninstall interrupted. Run \"uninstall\" again to remove the remaining files."}
	UNINSTALL_MATCHED_ALL     = Line{Type: "UNINSTALL_MATCHED_ALL", Message: "The provided filters match all assets. This will remove the entire installation."}
	UNINSTALL_ORPHANS         = Line{Type: "UNINSTALL_ORPHANS", Message: "Also removing assets that are no longer needed:"}
	UNINSTALL_PARTIAL         = Line{Type: "UNINSTALL_PARTIAL", Message: "Partially uninstalled. Make sure the game isn't running, then try again to remove the remaining files from:"}
	UNINSTALL_SUCCESS         = Line{Type: "UNINSTALL_SUCCESS", Message: "Uninstalled."}
	UNINSTALLING              = Line{Type: "UNINSTALLING", Message: "Uninstalling..."}
	UPDATE_FAILURE            = Line{Type: "UPDATE_FAILURE", Message: "Update failed."}
	UPDATE_FOUND              = Line{Type: "UPDATE_FOUND", Message: "Update found:"}
	UPDATE_INTERRUPTED        = Line{Type: "UPDATE_INTERRUPTED", Message: "Update interrupted. Run \"update\" or \"verify\" again to finish updating."}
	UPDATE_PARTIAL            = Line{Type: "UPDATE_PARTIAL", Message: "Partially updated. You may need to run the \"verify\" command."}
	UPDATE_SUCCESS            = Line{Type: "UPDATE_SUCCESS", Message: "Updated."}
	UTILITIES_CHECK_SKIPPED   = Line{Type: "UTILITIES_CHECK_SKIPPED", Message: "Couldn't check the installation utilities:"}
	UTILITIES_DAMAGED         = Line{Type: "UTILITIES_DAMAGED", Message: "Installation utilities are damaged:"}
	UTILITIES_FAILURE         = Line{Type: "UTILITIES_FAILURE", Message: "Couldn't register the uninstaller. " + config.UTILITIES_FAILURE_HINT}
	UTILITIES_REPAIR_FAILED   = Line{Type: "UTILITIES_REPAIR_FAILED", Message: fmt.Sprintf("The following utilities were unable to be repaired. Close any other windows related to %s and then run \"verify\" again:", config.PRODUCT_NAME)}
	UTILITIES_REPAIRED        = Line{Type: "UTILITIES_REPAIRED", Message: "Repaired installation utilities:"}
	UTILITIES_SUCCESS         = Line{Type: "UTILITIES_SUCCESS", Message: "Downloaded installation utilities."}
	UTILITIES_VERIFIED        = Line{Type: "UTILITIES_VERIFIED", Message: "Installation utilities verified."}
	VERIFY_INTERRUPTED        = Line{Type: "VERIFY_INTERRUPTED", Message: "Verification interrupted. Run \"verify\" again to finish checking the installation."}
	VERSION_GAME              = Line{Type: "VERSION_GAME", Message: "Game version:"}
	VERSION_INSTALLER         = Line{Type: "VERSION_INSTALLER", Message: "Installer version:"}
	PROGRESS                  = Line{Type: "PROGRESS", Index: 0, Total: 0, Message: ""}
	ERROR                     = Line{Type: "ERROR", Message: ""}
)
