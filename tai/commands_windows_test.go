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

func TestUninstallCanBeFinishedOnceTheGameIsClosed(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE)
	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")
	// Windows won't delete a file that's in use.
	running, err := os.Open(s.path(CORE.file()))
	if err != nil {
		t.Fatalf("open a file: %v", err)
	}
	s.tai("uninstall", "-y").expect(0, "UNINSTALL_PARTIAL")
	if !s.isRegistered() {
		t.Error("the uninstaller isn't in the Registry, so it can't be run again")
	}

	running.Close()
	s.tai("uninstall", "-y").expect(0, "UNINSTALL_SUCCESS")
	if entries, err := os.ReadDir(s.root); err != nil || len(entries) != 0 {
		t.Errorf("got %v (%v), want an empty directory", entries, err)
	}
	if s.isRegistered() {
		t.Error("the uninstaller is still in the Registry")
	}
}

func TestVerifyDoesntPassWithoutDirectX(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE)
	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")

	// The CDN doesn't have it either, so nothing is ever really installed.
	missing := filepath.Join(s.home, WITHOUT_DIRECTX)
	if err := os.WriteFile(missing, nil, os.FileMode(0644)); err != nil {
		t.Fatalf("take DirectX away: %v", err)
	}
	s.tai("verify", "-y").expect(1, "PREREQUISITES_DOWNLOADING", "ERROR")

	if err := os.Remove(missing); err != nil {
		t.Fatalf("put DirectX back: %v", err)
	}
	s.tai("verify", "-y").expect(0, "INSTALL_VERIFIED")
}
