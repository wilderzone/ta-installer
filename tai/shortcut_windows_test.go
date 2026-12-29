package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jxeng/shortcut"
	"wilderzone.org/tai/internal/config"
	"wilderzone.org/tai/internal/winshell"
)

func TestGameShortcutsCarryAnAppIDEach(t *testing.T) {
	directory := t.TempDir()
	target, err := os.Executable()
	if err != nil {
		t.Fatalf("locate a target: %v", err)
	}
	game := shortcut.Shortcut{Target: target, WorkingDirectory: directory}
	pugs := game
	pugs.Arguments = "-hostx=" + config.LOGIN_SERVER_PUG

	// Twice, because verify writes the shortcuts again over the ones install wrote.
	for range 2 {
		if err := createGameShortcuts(directory, game, pugs); err != nil {
			t.Fatalf("create shortcuts: %v", err)
		}
		// Each login server's shortcut needs its own ID, or the taskbar couldn't tell which of
		// them to pin for a running game.
		for name, want := range map[string]string{config.SHORTCUT_NAME_MAIN: config.APP_ID_MAIN, config.SHORTCUT_NAME_PUG: config.APP_ID_PUG} {
			if got, err := winshell.ShortcutAppID(filepath.Join(directory, name)); err != nil || got != want {
				t.Errorf("%s: got AppUserModelID %q (%v), want %q", name, got, err, want)
			}
		}
	}
}

func TestShortcutsGoWithoutAnAppIDUnlessGivenOne(t *testing.T) {
	path := filepath.Join(t.TempDir(), config.UNINSTALL_SHORTCUT_NAME)
	target, err := os.Executable()
	if err != nil {
		t.Fatalf("locate a target: %v", err)
	}
	if err := createShortcut(shortcut.Shortcut{ShortcutPath: path, Target: target}, ""); err != nil {
		t.Fatalf("create shortcut: %v", err)
	}
	// The uninstaller isn't the game, so its windows mustn't be mistaken for the game's.
	if got, err := winshell.ShortcutAppID(path); err != nil || got != "" {
		t.Errorf("got AppUserModelID %q (%v), want none", got, err)
	}
}
