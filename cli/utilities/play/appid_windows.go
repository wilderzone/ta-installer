package main

import (
	"fmt"
	"io"

	"golang.org/x/sys/windows"
	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/winshell"
)

// The flags of a process's startup information that say what its title holds.
const STARTF_TITLEISLINKNAME = 0x00000800
const STARTF_TITLEISAPPID = 0x00001000
const STARTF_PREVENTPINNING = 0x00002000

// startupTitle returns the title in this process's startup information, along with the flags
// that say what it holds: the shortcut it was started from, if it was started by the shell,
// or an AppUserModelID it was given.
func startupTitle() (string, uint32) {
	var startup windows.StartupInfo
	if windows.GetStartupInfo(&startup) != nil || startup.Title == nil {
		return "", 0
	}
	return windows.UTF16PtrToString(startup.Title), startup.Flags
}

// gameAppID returns the AppUserModelID to start the game with, and whether its windows can be
// pinned to the taskbar.
//
// The taskbar groups and pins windows by the process that owns them, and the game isn't the
// process a shortcut starts: this launcher is. On its own, the game would get a taskbar button
// of its own, and pinning it would pin the game's executable, which can't reach a login server
// by itself. Started with the AppUserModelID of the shortcut this launcher was started from,
// the game shares that shortcut's button, and pinning it pins the shortcut instead.
//
// Without an ID to pass on - this launcher wasn't started from a shortcut, or from one written
// before shortcuts had IDs - there's no shortcut for the taskbar to pin in the game's place,
// so the game's windows can't be pinned at all.
func gameAppID(log io.Writer) (string, bool) {
	title, flags := startupTitle()
	// Started with an ID already, which is passed on as it is: pinnable or not.
	if flags & STARTF_TITLEISAPPID != 0 && title != "" {
		pinnable := flags & STARTF_PREVENTPINNING == 0
		fmt.Fprintf(log, "Taskbar: %s, as given (pinnable=%t)\n", title, pinnable)
		return title, pinnable
	}
	if flags & STARTF_TITLEISLINKNAME == 0 || title == "" {
		fmt.Fprintln(log, "Taskbar: not started from a shortcut, so the game can't be pinned.")
		return config.UNPINNABLE_APP_ID, false
	}
	link := title
	appID, err := winshell.ShortcutAppID(link)
	if err != nil {
		fmt.Fprintf(log, "Taskbar: couldn't read an AppUserModelID, so the game can't be pinned: %s\n", err.Error())
		return config.UNPINNABLE_APP_ID, false
	}
	if appID == "" {
		fmt.Fprintf(log, "Taskbar: %s has no AppUserModelID, so the game can't be pinned.\n", link)
		return config.UNPINNABLE_APP_ID, false
	}
	fmt.Fprintf(log, "Taskbar: %s, from %s\n", appID, link)
	return appID, true
}
