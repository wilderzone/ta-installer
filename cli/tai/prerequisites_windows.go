package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/protocol"
)

// directXInstalled reports whether the part of DirectX 9 that the game needs is installed.
//
// This is a variable so that tests never set off a real DirectX installation.
var directXInstalled = func() bool {
	// Note that the Windows directory must be joined from a rooted path:
	// filepath.Join("C:", ...) yields the drive-relative "C:Windows", which never resolves.
	windowsDirectory := os.Getenv("SystemRoot")
	if windowsDirectory == "" {
		windowsDirectory = filepath.Join("C:\\", "Windows")
	}
	return fileExists(filepath.Join(windowsDirectory, "SysWOW64", "d3dx9_24.dll"))
}

func prerequisites(ctx context.Context, console *Console, arguments arguments) error {
	if directXInstalled() {
		return nil
	}

	console.Log(protocol.PREREQUISITES_REQUIRED)

	// Download the prerequisites asset.
	console.Log(protocol.PREREQUISITES_DOWNLOADING)
	spinner := console.Spin("")
	err := download(ctx, config.DEFAULT_REPO, arguments.path, config.PREREQUISITES, nil)
	spinner.Stop()
	if err != nil {
		if cancelled := ctx.Err(); cancelled != nil {
			return cancelled
		}
		return userErrorf(err, "Couldn't install the DirectX 9 package.")
	}

	console.Log(protocol.PREREQUISITES_INSTALLING)

	// Run both DX9 installation stages. The first stage only unpacks the
	// redistributable into the temp directory, so it needs no special permissions.
	prerequisite1 := filepath.Join(arguments.path, config.PREREQUISITES.Destination, config.PREREQUISITES.Files[0].File)
	command1 := exec.CommandContext(ctx, prerequisite1, "/T:" + filepath.Join(arguments.path, config.TEMP_DIRECTORY, "dx"), "/Q")
	err = command1.Run()
	if err != nil {
		return fmt.Errorf("extract DirectX 9 redistributable: %w", err)
	}

	// This is the last point at which the run can be stopped cleanly: the elevated stage
	// below runs as another user, out of this process's reach, so cancelling once it has
	// started would leave a half-installed runtime behind.
	if cancelled := ctx.Err(); cancelled != nil {
		return cancelled
	}

	// The second stage writes into the Windows directory, so it must be elevated.
	// This is the only step that requires administrator permission, so the user is
	// only prompted when DirectX 9 is genuinely missing.
	//
	// Its exit code is treated as a hint rather than a verdict: the installed
	// runtime is the real signal, so a non-zero exit is not fatal until the check
	// below has also failed. This tolerates codes that report success in disguise,
	// such as 3010 (success, reboot required).
	prerequisite2 := filepath.Join(arguments.path, config.TEMP_DIRECTORY, "dx", "DXSETUP.exe")
	setupErr := runElevated(prerequisite2, "/silent")
	// The exit code is only a hint (see above), so this error is otherwise dropped when the
	// runtime turns out to be present. Surface it for debugging regardless.
	console.Detail("directx 9 setup", setupErr)

	// Confirm the runtime the game actually needs is present.
	if directXInstalled() {
		return nil
	}

	if setupErr != nil {
		return fmt.Errorf("run DirectX 9 setup: %w", setupErr)
	}
	return userErrorf(nil, "DirectX 9 setup finished, but the DirectX 9 runtime still isn't installed. Try installing DirectX 9 manually, then run the installer again.")
}
