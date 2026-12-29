package console

import (
	"os"

	"golang.org/x/sys/windows"
)

// supportsEscapes reports whether the file is a console that acts on the escape codes used for
// colour and redrawing (rather than printing them as text). supportsEscapes also enables this
// functionality where possible.
func supportsEscapes(file *os.File) bool {
	handle := windows.Handle(file.Fd())
	mode := uint32(0)
	// A pipe, a file, or NUL isn't a console, so it has no mode to read.
	err := windows.GetConsoleMode(handle, &mode)
	if err != nil {
		return false
	}
	if mode & windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0 {
		return true
	}
	// This is only refused by the legacy console (an option in the console window's properties),
	// which can't act on escape codes at all.
	err = windows.SetConsoleMode(handle, mode | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
	return err == nil
}
