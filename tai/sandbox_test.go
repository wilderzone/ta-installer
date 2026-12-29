package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"wilderzone.org/tai/internal/config"
)

// These tell the test binary to act as the CLI, inside the given sandbox.
const SANDBOX_CDN_VARIABLE = "TAI_TEST_CDN"
const SANDBOX_HOME_VARIABLE = "TAI_TEST_HOME"

// RUN_TIMEOUT is how long a run of the CLI can take before it's considered to have hung.
const RUN_TIMEOUT = 30 * time.Second

func TestMain(m *testing.M) {
	cdn, home := os.Getenv(SANDBOX_CDN_VARIABLE), os.Getenv(SANDBOX_HOME_VARIABLE)
	if cdn == "" && home == "" {
		os.Exit(m.Run())
	}
	// Half a sandbox would let the CLI out into the real system.
	if cdn == "" || home == "" {
		panic("incomplete sandbox")
	}
	config.DEFAULT_REPO = cdn
	enterSandbox(home)
	main()
	os.Exit(0)
}

// sandbox is everything that a run of the CLI can reach.
type sandbox struct {
	t    *testing.T
	// Stands in for the official CDN, which hosts TAI's own packages.
	cdn  *repository
	// Hosts the game. It's separate from the CDN, as a custom repository would be.
	repo *repository
	// Stands in for the user's home, for whatever is put outside the installation.
	home string
	// The installation directory, which doesn't exist to begin with.
	root string
}

// newSandbox creates a sandbox, and has the test run alongside the others that use one.
func newSandbox(t *testing.T) *sandbox {
	t.Helper()
	t.Parallel()
	directory := t.TempDir()
	s := &sandbox{
		t:    t,
		cdn:  newRepository(t),
		repo: newRepository(t),
		home: filepath.Join(directory, "home"),
		root: filepath.Join(directory, "Tribes Ascend"),
	}
	s.cdn.publishUtilities(SCRIPT)
	s.cdn.publishRuntime()
	t.Cleanup(func() { cleanSandbox(s.home) })
	return s
}

// command prepares a run of the CLI. Nothing is connected to its standard input, so it's
// answered with a "no" if it asks anything.
func (s *sandbox) command(arguments ...string) *exec.Cmd {
	s.t.Helper()
	executable, err := os.Executable()
	if err != nil {
		s.t.Fatalf("locate the test binary: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), RUN_TIMEOUT)
	s.t.Cleanup(cancel)
	command := exec.CommandContext(ctx, executable, arguments...)
	command.Env = append(os.Environ(), SANDBOX_CDN_VARIABLE + "=" + s.cdn.URL, SANDBOX_HOME_VARIABLE + "=" + s.home)
	return command
}

// subcommand prepares a run of a subcommand against the sandbox's installation and repository.
func (s *sandbox) subcommand(name string, arguments ...string) *exec.Cmd {
	s.t.Helper()
	return s.command(append([]string{name, "-m", "--path=" + s.root, "--repo=" + s.repo.URL}, arguments...)...)
}

// run runs a prepared command to its end.
func (s *sandbox) run(command *exec.Cmd) result {
	s.t.Helper()
	output, err := command.CombinedOutput()
	if command.ProcessState == nil {
		s.t.Fatalf("run the CLI: %v", err)
	}
	return result{t: s.t, arguments: command.Args[1:], output: string(output), code: command.ProcessState.ExitCode()}
}

// tai runs a subcommand against the sandbox's installation and repository.
func (s *sandbox) tai(name string, arguments ...string) result {
	s.t.Helper()
	return s.run(s.subcommand(name, arguments...))
}

// interrupt runs a subcommand as tai does, but asks it to stop while it's downloading the given asset.
func (s *sandbox) interrupt(asset fixture, name string, arguments ...string) result {
	s.t.Helper()
	command := s.subcommand(name, arguments...)
	stdin, err := command.StdinPipe()
	if err != nil {
		s.t.Fatalf("connect to the CLI: %v", err)
	}
	requested := s.repo.stall(asset)
	go func() {
		<-requested
		_, _ = io.WriteString(stdin, "cancel\n")
	}()
	return s.run(command)
}

// path returns the location of one of the installation's files.
func (s *sandbox) path(file string) string {
	return filepath.Join(s.root, file)
}

// write puts a file in the installation.
func (s *sandbox) write(file string, contents string) {
	s.t.Helper()
	err := os.MkdirAll(filepath.Dir(s.path(file)), os.FileMode(0755))
	if err == nil {
		err = os.WriteFile(s.path(file), []byte(contents), os.FileMode(0755))
	}
	if err != nil {
		s.t.Fatalf("write %s: %v", file, err)
	}
}

func (s *sandbox) expectFile(file string, want string) {
	s.t.Helper()
	contents, err := os.ReadFile(s.path(file))
	if err != nil || string(contents) != want {
		s.t.Errorf("%s: got %q (%v), want %q", file, contents, err, want)
	}
}

// expectAssets checks that the files of the given assets are installed.
func (s *sandbox) expectAssets(want ...fixture) {
	s.t.Helper()
	for _, asset := range want {
		s.expectFile(asset.file(), asset.contents)
	}
}

// expectMissing checks that a file or directory isn't in the installation. An empty name stands
// for the installation itself.
func (s *sandbox) expectMissing(file string) {
	s.t.Helper()
	if _, err := os.Lstat(s.path(file)); !errors.Is(err, fs.ErrNotExist) {
		s.t.Errorf("got something at %s, want nothing", s.path(file))
	}
}

// expectManifest checks which assets the installation's manifest lists, in any order. One that's
// only there for another asset's sake is marked as such (eg, "Core (automatic)").
func (s *sandbox) expectManifest(version uint32, want ...string) {
	s.t.Helper()
	contents, err := os.ReadFile(s.path("manifest.json"))
	if err != nil {
		s.t.Fatalf("read the manifest: %v", err)
	}
	manifest := Manifest{}
	if err := json.Unmarshal(contents, &manifest); err != nil {
		s.t.Fatalf("decode the manifest: %v", err)
	}
	got := []string{}
	for _, asset := range manifest.Assets {
		name := asset.Name
		if asset.Automatic {
			name += " (automatic)"
		}
		got = append(got, name)
	}
	slices.Sort(got)
	slices.Sort(want)
	if manifest.Version != version || !slices.Equal(got, want) {
		s.t.Errorf("got a manifest of v%d %q, want v%d %q", manifest.Version, got, version, want)
	}
}

// hasDesktopShortcut reports whether the game has a shortcut on the user's desktop.
func (s *sandbox) hasDesktopShortcut() bool {
	return fileExists(filepath.Join(s.home, "Desktop", config.SHORTCUT_NAME_MAIN))
}

// result is what came of a run of the CLI.
type result struct {
	t         *testing.T
	arguments []string
	output    string
	code      int
}

// events returns the message of each JSON line in the output, by the line's type.
func (r result) events() map[string]string {
	events := map[string]string{}
	for line := range strings.Lines(r.output) {
		// A prompt doesn't end its line, so there can be one before the JSON.
		_, object, _ := strings.Cut(line, "{")
		event := struct{ Type, Message string }{}
		if json.Unmarshal([]byte("{" + object), &event) == nil {
			events[event.Type] = event.Message
		}
	}
	return events
}

// expect checks the run's exit code, and that it reported events of the given types. Whatever
// else it reported doesn't matter, and neither does how any of it was worded.
func (r result) expect(code int, types ...string) {
	r.t.Helper()
	events := r.events()
	reported := true
	for _, want := range types {
		_, found := events[want]
		reported = reported && found
	}
	if r.code != code || !reported {
		r.t.Fatalf("tai %q: got exit code %d and:\n%s\nwant exit code %d and %q", r.arguments, r.code, r.output, code, types)
	}
}
