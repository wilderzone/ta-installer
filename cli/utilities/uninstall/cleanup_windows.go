package main

import (
	"fmt"

	"wilderzone.org/tai/internal/winshell"
)

// scheduleCleanup launches a detached batch script that removes the install directory once
// this process exits and unlocks the last remaining file (this executable). The script
// retries until the removal succeeds, then deletes itself.
func scheduleCleanup(game string) {
	_ = winshell.RunScript("tai-uninstall-cleanup",
		":retry",
		fmt.Sprintf(`rmdir /s /q "%s" 2>nul`, game),
		fmt.Sprintf(`if exist "%s" (`, game),
		"ping 127.0.0.1 -n 2 >nul",
		"goto retry",
		")",
	)
}
