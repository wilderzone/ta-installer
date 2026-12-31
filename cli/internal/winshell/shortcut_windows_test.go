package winshell

import (
	"path/filepath"
	"testing"
)

func TestShortcutAppIDOfAMissingShortcut(t *testing.T) {
	if _, err := ShortcutAppID(filepath.Join(t.TempDir(), "Missing.lnk")); err == nil {
		t.Error("got no error for a shortcut that doesn't exist")
	}
}
