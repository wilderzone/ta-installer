package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/installation"
)

const PREFIX_DIRECTORY = "Prefix"
const UMU_DIRECTORY = "umu"
const UMU_EXECUTABLE = "umu-run"

// The Windows user that Proton runs every game as, whoever is logged in.
const PROTON_USER = "steamuser"

// The identifier umu uses to look up per-game fixes. Tribes: Ascend's Steam application ID
// opts the standalone build into the same Proton fixes the Steam release gets. If those
// fixes ever do something the standalone build dislikes, "umu-default" turns them off.
const UMU_GAME_ID = "umu-17080"

func runtimeDirectory(game string) string {
	return filepath.Join(game, config.RUNTIME_DIRECTORY)
}

func prefixDirectory(game string) string {
	return filepath.Join(game, PREFIX_DIRECTORY)
}

// documentsDirectory returns the documents directory the game sees: the one inside the
// prefix, of the user Proton runs every game as.
func documentsDirectory(game string) (string, error) {
	return filepath.Join(prefixDirectory(game), "pfx", "drive_c", "users", PROTON_USER, "Documents"), nil
}

func umuExecutable(game string) string {
	return filepath.Join(runtimeDirectory(game), UMU_DIRECTORY, UMU_EXECUTABLE)
}

// protonDirectory finds the unpacked Proton build inside the runtime directory. The build is
// located by looking for the "proton" entry point rather than by name, so that publishing a
// newer build doesn't need a matching change here.
func protonDirectory(game string) (string, error) {
	entries, err := os.ReadDir(runtimeDirectory(game))
	if err != nil {
		return "", fmt.Errorf("read the runtime directory: %w", err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		candidate := filepath.Join(runtimeDirectory(game), entry.Name())
		if _, err := os.Stat(filepath.Join(candidate, "proton")); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("no Proton build found in %s", runtimeDirectory(game))
}

// windowsPath converts an absolute Unix path to the form the game sees from inside the
// prefix. Wine maps the whole filesystem onto the Z: drive, so no prefix surgery is needed
// to make an installation outside the prefix reachable.
func windowsPath(path string) string {
	return "Z:" + strings.ReplaceAll(path, "/", `\`)
}

// runtimeEnvironment returns the configuration for umu and Proton. It's kept separate
// from the command so that the contract it describes can be logged and tested directly.
//
// Nothing here disables umu's own runtime updates. The Proton build in the Runtime directory is
// pinned and checksummed by the installer, but the container it runs inside lives in the user's
// data directory and belongs to umu - pinning that only stops umu repairing an installation TAI
// has no way to repair itself.
func runtimeEnvironment(game string, proton string) []string {
	return []string{
		"GAMEID=" + UMU_GAME_ID,
		"STORE=none",
		"PROTONPATH=" + proton,
		"WINEPREFIX=" + prefixDirectory(game),
		"PROTON_VERB=waitforexitandrun",
		// Proton gives the installation's parent a drive letter of its own, the way Steam
		// does with a library folder. umu leaves this empty for an executable it was handed
		// by path, and Proton then reports the empty path as an error and carries on
		// without the mapping.
		"STEAM_COMPAT_INSTALL_PATH=" + game,
	}
}

// runtimeCommand builds a command that runs a Windows executable inside this installation's
// prefix. Everything umu needs is passed through the environment; nothing is written to the
// user's shell configuration or to a wrapper script.
func runtimeCommand(game string, log io.Writer, executable string, args ...string) (*exec.Cmd, error) {
	proton, err := protonDirectory(game)
	if err != nil {
		return nil, err
	}

	environment := runtimeEnvironment(game, proton)

	command := exec.Command(umuExecutable(game), append([]string{executable}, args...)...)
	command.Env = append(os.Environ(), environment...)

	// Log the launch arguments.
	fmt.Fprintln(log, strings.Join(command.Args, " "))
	for _, variable := range environment {
		fmt.Fprintf(log, "\t%s\n", variable)
	}

	// Written to both stdout and stderr, so that a launch from a terminal still shows what it's
	// doing while a launch from a shortcut (which has no console) still leaves a record.
	command.Stdout = io.MultiWriter(os.Stdout, log)
	command.Stderr = io.MultiWriter(os.Stderr, log)

	return command, nil
}

// prepareRuntime creates the prefix if it isn't there yet.
//
// This is also what makes umu fetch its container image, which it keeps in the user's data
// directory rather than in the installation - several hundred megabytes that would otherwise
// be paid for on the first launch, with nothing on screen to explain the wait. The installer
// runs this at the end of an install for exactly that reason, but launching falls back to it
// so that an installation whose utilities arrived late still works.
func prepareRuntime(game string, log io.Writer) error {
	if _, err := os.Stat(filepath.Join(prefixDirectory(game), "pfx", "drive_c", "windows")); err == nil {
		return nil
	}

	err := os.MkdirAll(prefixDirectory(game), os.FileMode(0755))
	if err != nil {
		return fmt.Errorf("create the prefix directory: %w", err)
	}

	// wineboot only initialises the prefix and exits, which is all this needs; the point
	// is the setup umu does around it.
	command, err := runtimeCommand(game, log, "wineboot", "-u")
	if err != nil {
		return err
	}
	err = command.Run()
	if err != nil {
		return fmt.Errorf("prepare the compatibility layer: %w", err)
	}

	return nil
}

// launchGame starts the game inside the compatibility layer, which must have been set up
// already (see prepareRuntime), and waits for it to exit.
func launchGame(game string, loginServer string, log io.Writer) error {
	working := installation.BinariesDirectory(game)
	err := os.MkdirAll(filepath.Join(game, config.LOGS_DIRECTORY), os.FileMode(0755))
	if err != nil {
		return fmt.Errorf("create the logs directory: %w", err)
	}

	arguments := gameArguments(loginServer)
	command, err := runtimeCommand(game, log, filepath.Join(working, config.GAME_BINARY_NAME), arguments...)
	if err != nil {
		return err
	}
	command.Dir = working

	return command.Run()
}
