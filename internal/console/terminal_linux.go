package console

import (
	"os"
)

// supportsEscapes reports whether the file is a terminal that acts on the escape
// codes used for colour and redrawing (rather than printing them as text).
// A terminal that sets TERM=dumb can't show them either.
func supportsEscapes(file *os.File) bool {
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode() & os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb"
}
