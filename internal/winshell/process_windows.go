package winshell

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

// HideWindow keeps a console program from opening a window of its own.
func HideWindow(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}

// RunScript starts a batch script that carries on after this process exits, and deletes itself
// once it's done. This is how a program replaces or removes files that stay locked until it
// exits, such as its own executable.
func RunScript(name string, lines ...string) error {
	path := filepath.Join(os.TempDir(), name + ".bat")
	// The script is written in UTF-8, so cmd needs to be told to read it as such, or it won't find
	// a path with an accented letter in it. It would also mistake a "%" in a path for a variable.
	script := "@echo off\r\nchcp 65001 >nul\r\n"
	for _, line := range lines {
		script += strings.ReplaceAll(line, "%", "%%") + "\r\n"
	}
	script += "del /f /q \"%~f0\"\r\n"
	err := os.WriteFile(path, []byte(script), os.FileMode(0644))
	if err != nil {
		return err
	}
	// Run it from the temp directory, so it doesn't hold on to a directory that it's removing.
	// It's started by name, since cmd can't start a path with certain characters in it (eg, "&").
	command := exec.Command("cmd", "/c", `.\` + name + ".bat")
	command.Dir = os.TempDir()
	HideWindow(command)
	return command.Start()
}
