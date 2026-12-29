package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/installation"
)

// prepareRuntime does nothing here. Windows runs the game directly, so there is no
// compatibility layer to set up - the DirectX 9 runtime the game needs is installed by the
// installer, not by this.
func prepareRuntime(game string, log io.Writer) error {
	return nil
}

// documentsDirectory returns the user's documents directory, asked of Windows the same way
// TAMods asks for it, so that a directory that's been moved (eg, into OneDrive) is followed.
func documentsDirectory(game string) (string, error) {
	return windows.KnownFolderPath(windows.FOLDERID_Documents, 0)
}

// launchGame starts the game, and waits for it to exit so that TAMods can be removed again.
// This launcher has no window of its own, so waiting leaves nothing on screen.
//
// The game manages its own log output; it isn't included in the launcher's logs.
func launchGame(game string, loginServer string, log io.Writer) error {
	working := installation.BinariesDirectory(game)
	path := filepath.Join(working, config.GAME_BINARY_NAME)
	arguments := append([]string{path}, gameArguments(loginServer)...)
	appID, pinnable := gameAppID(log)

	fmt.Fprintln(log, strings.Join(arguments, " "))

	process, err := startProcess(path, arguments, working, appID, pinnable)
	if err != nil {
		return err
	}
	state, err := process.Wait()
	if err != nil {
		return fmt.Errorf("wait for the game to exit: %w", err)
	}
	if !state.Success() {
		return fmt.Errorf("the game exited with %s", state)
	}
	return nil
}

// startProcess starts a program with an AppUserModelID, which the taskbar uses to group windows.
func startProcess(path string, arguments []string, directory string, appID string, pinnable bool) (*os.Process, error) {
	application, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	commandLine, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(arguments))
	if err != nil {
		return nil, err
	}
	working, err := windows.UTF16PtrFromString(directory)
	if err != nil {
		return nil, err
	}
	title, err := windows.UTF16PtrFromString(appID)
	if err != nil {
		return nil, err
	}

	startup := windows.StartupInfo{Title: title, Flags: STARTF_TITLEISAPPID}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	if !pinnable {
		startup.Flags |= STARTF_PREVENTPINNING
	}
	var started windows.ProcessInformation
	err = windows.CreateProcess(application, commandLine, nil, nil, false, 0, nil, working, &startup, &started)
	if err != nil {
		return nil, fmt.Errorf("start %s: %w", path, err)
	}
	defer windows.CloseHandle(started.Thread)
	defer windows.CloseHandle(started.Process)

	// Found while the handle above still holds the process, so its ID can't have been reused.
	return os.FindProcess(int(started.ProcessId))
}
