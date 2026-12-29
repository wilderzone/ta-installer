package main

import (
	"os"
	"path/filepath"
	"testing"

	"wilderzone.org/tai/internal/config"
)

func TestUninstallCleansUpTheRestOfWindows(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE)
	settings := filepath.Join(s.home, "Documents", config.SETTINGS_DIRECTORY)
	if err := os.MkdirAll(settings, os.FileMode(0755)); err != nil {
		t.Fatalf("create the settings: %v", err)
	}

	// The settings belong to the player, so they're only removed if asked.
	for _, c := range []struct {
		arguments    []string
		keepSettings bool
	}{
		{[]string{"-y"}, true},
		{[]string{"-y", "--remove-settings"}, false},
	} {
		s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")
		if !s.isRegistered() {
			t.Error("the uninstaller isn't in the Registry")
		}
		s.tai("uninstall", c.arguments...).expect(0, "UNINSTALL_SUCCESS")
		if s.isRegistered() {
			t.Error("the uninstaller is still in the Registry")
		}
		if got := fileExists(settings); got != c.keepSettings {
			t.Errorf("uninstall %q: the settings are there: %t, want %t", c.arguments, got, c.keepSettings)
		}
	}
}

func TestUninstallAnAssetKeepsTheGameRegistered(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE, RAINDANCE)
	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")
	s.tai("uninstall", "--remove=Raindance").expect(0, "UNINSTALL_SUCCESS")
	if !s.isRegistered() {
		t.Error("the game is still installed, but the uninstaller isn't in the Registry")
	}
}
