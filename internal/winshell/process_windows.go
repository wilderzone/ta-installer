package winshell

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
	script := strings.Join(slices.Concat([]string{"@echo off"}, lines, []string{`del /f /q "%~f0"`}), "\r\n") + "\r\n"
	err := os.WriteFile(path, []byte(script), os.FileMode(0644))
	if err != nil {
		return err
	}
	command := exec.Command("cmd", "/c", path)
	// Run it from the temp directory, so it doesn't hold on to a directory that it's removing.
	command.Dir = os.TempDir()
	HideWindow(command)
	return command.Start()
}
