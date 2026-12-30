package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"wilderzone.org/tai/internal/config"
)

// These test each of the subcommands from the outside: they run the CLI as a process of its own,
// as the GUI and the installation utilities do, and check what it leaves on disk. Nothing here
// depends on how the CLI is put together, or on how its messages are worded.

func TestInstall(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(3, CORE, TEXTURES, ARX_NOVENA, RAINDANCE)

	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")

	s.expectManifest(3, "Core", "Map Textures", "Arx Novena", "Raindance")
	s.expectAssets(CORE, TEXTURES, ARX_NOVENA, RAINDANCE)
	for _, file := range PACKAGED_FILES {
		s.expectFile(file, SCRIPT)
	}
	s.expectMissing(config.TEMP_DIRECTORY)
	if !s.hasDesktopShortcut() {
		t.Error("there's no shortcut on the desktop")
	}
}

func TestInstallAddsToAnExistingInstallation(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE, TEXTURES, ARX_NOVENA, RAINDANCE)
	s.tai("install", "-y", "--include=Arx Novena").expect(0, "INSTALLING_DEPENDENCIES", "INSTALL_SUCCESS")
	s.expectManifest(1, "Arx Novena", "Core (automatic)", "Map Textures (automatic)")

	// The core is already installed, so it doesn't matter that it can't be downloaded.
	s.repo.publish(2, CORE, TEXTURES, ARX_NOVENA, RAINDANCE)
	s.repo.withdraw(CORE)
	s.tai("install", "-y", "--include=Raindance").expect(0, "INSTALL_SUCCESS")
	s.expectAssets(CORE, TEXTURES, ARX_NOVENA, RAINDANCE)
	// The version stays behind, so that an update still brings the other assets up to date.
	s.expectManifest(1, "Arx Novena", "Core (automatic)", "Map Textures (automatic)", "Raindance")
}

func TestInstallRefusesWhatCantWork(t *testing.T) {
	s := newSandbox(t)
	huge := CORE
	huge.UnpackedSize = 1 << 60
	s.repo.publish(1, huge, TEXTURES, ARX_NOVENA)

	for _, argument := range []string{"--include=Nonexistent", "--exclude=Map Textures", "--stop-if-short"} {
		s.tai("install", "-y", argument).expect(1, "ERROR")
		s.expectMissing("")
	}
}

func TestInstallThatPartlyFailsCanBeRepaired(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE, RAINDANCE)
	s.repo.withdraw(RAINDANCE)
	s.tai("install", "-y").expect(0, "INSTALL_PARTIAL")

	s.repo.publish(1, CORE, RAINDANCE)
	s.tai("verify", "-y").expect(0, "INSTALL_VERIFIED")
	s.expectAssets(CORE, RAINDANCE)
}

func TestInstallNeedsTheUtilities(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE)
	s.cdn.host(config.INSTALLATION_UTILITIES.Source, []byte("nonsense"))
	s.tai("install", "-y").expect(1, "ERROR")
	// It stops before it downloads the game, which is much larger.
	s.expectMissing(CORE.Name)

	s.cdn.publishUtilities(SCRIPT)
	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")
	s.expectAssets(CORE)
}

func TestInstallCanBeInterruptedAndResumed(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE)
	s.interrupt(CORE, "install", "-y").expect(1, "INSTALL_INTERRUPTED")
	s.expectMissing(config.TEMP_DIRECTORY)

	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")
	s.expectAssets(CORE)
}

// The GUI shows the readable output as it is, and picks these events out from among it.
func TestInstallReportsEventsAmongReadableOutput(t *testing.T) {
	s := newSandbox(t)
	huge := CORE
	huge.UnpackedSize = 1 << 60
	s.repo.publish(1, huge, RAINDANCE)
	s.repo.withdraw(RAINDANCE)

	s.run(s.command("install", "-y", "-p", "-c", "--path=" + s.root, "--repo=" + s.repo.URL)).
		expect(0, "INSUFFICIENT_SPACE", "DOWNLOAD_STARTED", "DOWNLOAD_COMPLETE", "INSTALL_PARTIAL")
}

func TestUpdate(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE, TEXTURES, RAINDANCE)
	s.tai("install", "-y", "--include=Raindance").expect(0, "INSTALL_SUCCESS")
	s.tai("check-updates").expect(0, "INSTALL_UP_TO_DATE")

	// The core has changed, and the map hasn't, but it needs something that it didn't before.
	core := newAsset("Core", "core", "the new game")
	raindance := newAsset("Raindance", "dlc", RAINDANCE.contents, "Core", "Map Textures")
	s.repo.publish(2, core, TEXTURES, ARX_NOVENA, raindance)
	s.repo.withdraw(raindance)
	s.tai("check-updates").expect(0, "UPDATE_FOUND")
	s.expectAssets(CORE)

	s.tai("update", "-y").expect(0, "UPDATE_SUCCESS")
	s.expectAssets(core, TEXTURES, raindance)
	// Nothing is added that wasn't asked for or needed.
	s.expectManifest(2, "Raindance", "Core (automatic)", "Map Textures (automatic)")
}

func TestUpdateWithoutEnoughSpaceChangesNothing(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE)
	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")

	huge := newAsset("Core", "core", "the new game")
	huge.UnpackedSize = 1 << 60
	s.repo.publish(2, huge)
	s.tai("update", "-y", "--stop-if-short").expect(1, "INSUFFICIENT_SPACE")
	s.expectAssets(CORE)
	// It's still the old version, so the update is found again next time.
	s.expectManifest(1, "Core")
}

func TestVerifyRepairsWhatIsDamaged(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE, RAINDANCE)
	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")
	// The map isn't damaged, so it doesn't matter that it can't be downloaded.
	s.repo.withdraw(RAINDANCE)
	for _, file := range append([]string{CORE.file()}, PACKAGED_FILES...) {
		s.write(file, "damaged")
	}

	s.tai("verify", "-y").expect(0, "ASSETS_ARE_DAMAGED", "UTILITIES_REPAIRED", "INSTALL_VERIFIED")
	s.expectAssets(CORE, RAINDANCE)
	for _, file := range PACKAGED_FILES {
		s.expectFile(file, SCRIPT)
	}
}

func TestVerifyDoesntPassWhenARepairIsDeclined(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE)
	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")

	for _, file := range append([]string{CORE.file()}, PACKAGED_FILES...) {
		s.write(file, "damaged")
		// Without -y, it asks first.
		s.tai("verify").expect(1, "ERROR")
		s.expectFile(file, "damaged")
		s.tai("verify", "-y").expect(0, "INSTALL_VERIFIED")
	}
}

func TestVerifyDoesntPassWhenTheUtilitiesCantBeRepaired(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE)
	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")
	s.write(PACKAGED_FILES[0], "damaged")
	s.cdn.host(config.INSTALLATION_UTILITIES.Source, []byte("nonsense"))
	s.tai("verify", "-y").expect(1, "UTILITIES_DAMAGED", "ERROR")
}

func TestVerifyDoesntPassWithoutTheUtilities(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE)
	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")
	s.cdn.host(config.UTILITIES_CHECKSUMS_SOURCE, []byte("nonsense"))

	// Being unable to check them is only a problem if they're missing.
	s.tai("verify", "-y").expect(0, "UTILITIES_CHECK_SKIPPED", "INSTALL_VERIFIED")
	if err := os.RemoveAll(s.path(config.INSTALLATION_UTILITIES_DIRECTORY)); err != nil {
		t.Fatalf("remove the utilities: %v", err)
	}
	s.tai("verify", "-y").expect(1, "UTILITIES_CHECK_SKIPPED", "ERROR")

	s.cdn.publishUtilities(SCRIPT)
	s.tai("verify", "-y").expect(0, "UTILITIES_REPAIRED", "INSTALL_VERIFIED")
}

func TestUninstall(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE)
	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")

	// Without -y, it asks first.
	s.tai("uninstall").expect(1, "ERROR")
	s.expectAssets(CORE)

	s.tai("uninstall", "-y").expect(0, "UNINSTALL_SUCCESS")
	if entries, err := os.ReadDir(s.root); err != nil || len(entries) != 0 {
		t.Errorf("got %v (%v), want an empty directory", entries, err)
	}
	if s.hasDesktopShortcut() {
		t.Error("the shortcut on the desktop is still there")
	}
}

func TestUninstallAnAsset(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE, TEXTURES, ARX_NOVENA, RAINDANCE)
	s.tai("install", "-y", "--include=Arx Novena,Raindance").expect(0, "INSTALL_SUCCESS")

	// A map would have to go along with the textures, so it asks first.
	s.tai("uninstall", "--remove=Map Textures").expect(1, "UNINSTALL_DEPENDENTS")
	s.expectAssets(CORE, TEXTURES, ARX_NOVENA, RAINDANCE)

	// Nothing else needs the textures once that map is gone, but the other map needs the core.
	s.tai("uninstall", "--remove=Arx Novena").expect(0, "UNINSTALL_SUCCESS")
	s.expectAssets(CORE, RAINDANCE)
	s.expectMissing(TEXTURES.Name)
	s.expectMissing(ARX_NOVENA.Name)
	s.expectManifest(1, "Core (automatic)", "Raindance")
}

func TestUninstallAnAssetThatCantBeRemovedYet(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE, TEXTURES, RAINDANCE)
	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")
	// A directory with something in it can't be removed as a file.
	if err := os.Remove(s.path(RAINDANCE.file())); err != nil {
		t.Fatalf("make way for the directory: %v", err)
	}
	s.write(RAINDANCE.file() + "/file.txt", "")

	s.tai("uninstall", "--remove=Raindance,Map Textures").expect(0, "UNINSTALL_PARTIAL")
	s.expectManifest(1, "Core", "Raindance")

	// It's still listed, so it can be removed once nothing's stopping it.
	if err := os.RemoveAll(s.path(RAINDANCE.file())); err != nil {
		t.Fatalf("remove the directory: %v", err)
	}
	s.tai("uninstall", "--remove=Raindance").expect(0, "UNINSTALL_SUCCESS")
	s.expectManifest(1, "Core")
}

// The uninstall utility runs the CLI that's installed beside it, and removes them both afterwards.
func TestUninstallFromInsideLeavesTheUtilities(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE)
	command := s.subcommand("uninstall", "-y")
	cli, err := os.ReadFile(command.Path)
	if err != nil {
		t.Fatalf("read the CLI: %v", err)
	}
	s.cdn.publishUtilities(string(cli))
	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")

	command.Path = s.path(filepath.Join(config.INSTALLATION_UTILITIES_DIRECTORY, config.CLI_NAME))
	s.run(command).expect(0, "UNINSTALL_SUCCESS")
	entries, err := os.ReadDir(s.root)
	if err != nil || len(entries) != 1 || entries[0].Name() != config.INSTALLATION_UTILITIES_DIRECTORY {
		t.Errorf("got %v (%v), want only the utilities to be left", entries, err)
	}
}

func TestCheck(t *testing.T) {
	s := newSandbox(t)
	s.tai("check").expect(0, "FREE_SPACE", "INSTALL_NOT_FOUND")
	s.write("manifest.json", "{}")
	s.tai("check").expect(0, "FREE_SPACE", "INSTALL_FOUND")
	s.write("manifest.json", "nonsense")
	s.tai("check").expect(1, "FREE_SPACE", "MANIFEST_UNREADABLE")
}

func TestCheckRepo(t *testing.T) {
	s := newSandbox(t)
	s.tai("check-repo").expect(0, "REPO_NOT_FOUND")
	s.repo.publish(1, CORE)
	s.tai("check-repo").expect(0, "REPO_FOUND")
}

func TestListFiltersTheManifest(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE, RAINDANCE)
	r := s.run(s.command("list", "-m", "--repo=" + s.repo.URL, "--include=dlc"))
	r.expect(0, "MANIFEST_CONTENTS")

	manifest := Manifest{}
	err := json.Unmarshal([]byte(r.events()["MANIFEST_CONTENTS"]), &manifest)
	if err != nil || len(manifest.Assets) != 1 || manifest.Assets[0].Name != "Raindance" {
		t.Errorf("got %+v (%v), want only Raindance", manifest, err)
	}
}

// The release job compares this message with the tag, so it has to be the version alone.
func TestVersion(t *testing.T) {
	s := newSandbox(t)
	if got := s.run(s.command("version", "-m")).events()["VERSION_INSTALLER"]; got != config.VERSION {
		t.Errorf("got %q, want %q", got, config.VERSION)
	}
}

// These are what a repository is put together with.
func TestAssetAndManifest(t *testing.T) {
	s := newSandbox(t)
	s.write("Core/file.txt", "the game")
	s.run(s.command("asset", "-m", "--name=Core", "--path=" + s.path("Core"))).expect(0, "ASSET_CREATED")
	if !fileExists(s.path("Core.zip")) {
		t.Error("the asset wasn't archived")
	}
	s.tai("manifest").expect(0, "MANIFEST_CREATED")
	s.expectManifest(0, "Core")
}
