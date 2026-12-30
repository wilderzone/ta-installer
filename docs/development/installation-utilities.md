---
order: 3
---

# Installation Utilities

Alongside the game, TAI installs a small set of helper executables into the `Installer` directory.

| Utility     | Purpose                                                                                                                               |
| :---------- | :------------------------------------------------------------------------------------------------------------------------------------ |
| `tai-cli`   | A local copy of TAI CLI.                                                                                                              |
| `play`      | Launches the game, after checking for updates and applying [TAMods](/development/installation-utilities#tamods) (if applicable). All launch shortcuts point at this utility instead of the game's executable, so any changes to the game's launch behaviour or compatibility layer can be easily managed between updates. |
| `uninstall` | Uninstalls the game. On Windows, it's run from the Control Panel or the Settings menu. On Linux, it's run from the applications menu or the game's right-click actions. |
| `update`    | Updates the game. On Linux, this is included in the game's right-click actions.                                                       |
| `verify`    | Verifies the game's files, and repairs any that are damaged or missing. On Linux, this is included in the game's right-click actions. |

The game doesn't work properly without these utilities (they select the login server and apply TAMods), so `install` stops if it can't download them, and `verify` restores any that are missing. For safety, the utilities are always downloaded from the Wilderzone CDN, even when `--repo` points to a different repository.

`uninstall`, `update`, and `verify` each run one subcommand of the local CLI, and show their progress and result in native dialogs (via [zenity](https://github.com/ncruces/zenity)) instead of terminal windows:
- A progress dialog follows the CLI's machine-readable output. Pressing "Cancel" asks the CLI to stop at its next safe point.
- A result dialog reports how the run went. "Show Details" opens the run's log, in the installation's `Logs` folder. Each run has its own log, labeled with the utility's name and when the run started (eg, `update-2026.12.01-09.30.00.txt`), and only the 3 most recent of each are kept. `uninstall` logs to `tai-uninstall.txt` in the temp directory, since it removes the installation.
- The CLI is always run with `-y`. Anything worth asking is asked by the utility first: `uninstall` runs `check`, so its confirmation can say exactly what will be deleted. The exception is a lack of free space, which `update` and `verify` only discover once they've checked the files: they're run with `--stop-if-short`, and if they stop, the utility asks whether to continue anyway, then runs them again.
- Passing `-s` runs a utility without any dialogs or questions. A utility exits with a non-zero status if the run failed, only partly succeeded, or was interrupted or declined.
- On Linux, the dialogs need `zenity`, `qarma`, or `matedialog`. Without one, a utility reopens itself in a terminal.


## Launching

Before it starts the game, `play` checks for an update, behind a "Checking for updates..." dialog that can skip the check. If there is one, it asks whether to install it first:
- **Update** installs it behind the same progress dialog as `update`, then starts the game. If the update doesn't complete, `play` explains what went wrong, and offers **Play Anyway** or **Close**. If there may not be enough free space, it asks whether to continue anyway first; **Cancel** starts the game on its current version, since nothing has been downloaded.
- **Play Now** starts the game straight away.

Nothing about the check should stand in the way of launching the game. Without a connection, when the check fails or takes longer than 10 seconds, or on Linux without a way to show dialogs, the game starts as it would have without it, and the reason is written to the launch's log in `Logs`. Like `update`, the check compares the installation with the default repository. `play -prepare`, which `install` runs on Linux to set up the compatibility layer, never checks for updates.

On Windows, each of the game's shortcuts carries an AppUserModelID (`Wilderzone.TribesAscend` or `Wilderzone.TribesAscend.PUGs`), and `play` starts the game with the ID of the shortcut it was started from. The taskbar uses the ID to tie the game's window back to the shortcut, so the game shares the shortcut's taskbar button. Pinning the game then pins the shortcut rather than `TribesAscend.exe`, which can't reach a login server by itself. If `play` is started any other way (eg, directly, or from a shortcut made by an older installer), pinning is disabled to prevent a broken pin from being created.


### TAMods

If the TAMods asset is installed, `play` loads [TAMods](https://www.tamods.org/) into the game on launch (using [the same DLL-swap method as T:A Launcher](https://github.com/Dylan-B-D/ta-launcher/blob/main/src-tauri/src/commands/launch_game.rs)). Before the game starts, each of the game's `FonixTtsDtSimple*.dll` text-to-speech libraries in `Binaries/Win32` is replaced with a copy of `Mods/TAMods/TAMods.dll`, and the original DLLs are set aside as `.tai-original` files. Once the game exits, the `FonixTtsDtSimple*.dll` DLLs are returned, so `verify` sees a complete installation. If `play` fails to return the original DLLs (eg, the computer lost power), it does so before the next launch. If TAMods can't be applied, the game starts without it, and the failure is recorded in the launch's log.


#### Configuration

TAMods reads its configuration (including Ubermenu and Routes) from `Documents/My Games/Tribes Ascend/TribesGame/config`, rather than from the installation. So once TAMods is applied, `play` copies all of its config assets to the Documents folder.

The files in the Documents folder belong to the player: Ubermenu saves its settings into its own files, and `config.lua` exists to be edited. So `play` only ever replaces its own copies. It records each copy it makes in `.tai-copied.json`, in the same directory, and on each launch:
- A file that isn't present yet is copied.
- A copy that's unchanged since it was copied is updated when the installation has a newer version. A copy that's been changed is left alone.
- A copy that's been deleted stays deleted (eg, deleting `config.lua` to disable Ubermenu).
- A file that `play` didn't put there is left alone, unless it's exactly the installation's version (eg, one that was set up by T:A Launcher). In this case, the file is treated as one of `play`'s copies from then on.

A summary of this process is included in the launch's log in `Logs`. Files that a newer version no longer includes aren't removed.


## Uninstalling

`uninstall` runs the CLI's `check` subcommand first, so its confirmation can say exactly what will happen: the installation folder, and everything in it, will be permanently deleted. If the installation's manifest can't be found/read, the prompt includes an additional warning (since there's no telling which of the files belong to the game). Cancel is the default answer.

On Windows, the game keeps its settings and logs outside the installation, in `Documents\My Games\Tribes Ascend`. If that folder exists, the confirmation includes a checkbox to delete it as well, and checking it runs the CLI with [`--remove-settings`](/cli/options). On Linux, the settings are inside the installation's Wine prefix (see [Platforms](/development/platforms#linux)), so they're always removed.

`uninstall` only removes the installation folder after a complete run, and only when nothing but the utilities directory remains. Otherwise, it reports a partial uninstall.
