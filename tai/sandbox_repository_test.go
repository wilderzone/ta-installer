package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"wilderzone.org/tai/internal/assets"
	"wilderzone.org/tai/internal/config"
)

// SCRIPT is what TAI's own packages are filled with: a program that does nothing.
const SCRIPT = "#!/bin/sh\n"

// fixture is an asset that a repository can publish. It has a single file.
type fixture struct {
	Asset
	contents string
}

// The assets of a small game. One of its maps depends on more than just the core.
var (
	CORE       = newAsset("Core", "core", "the game")
	TEXTURES   = newAsset("Map Textures", "dlc", "some textures")
	ARX_NOVENA = newAsset("Arx Novena", "dlc", "a map", "Core", "Map Textures")
	RAINDANCE  = newAsset("Raindance", "dlc", "another map", "Core")
)

// newAsset describes an asset whose file has the given contents.
func newAsset(name string, kind assets.AssetType, contents string, dependencies ...string) fixture {
	return fixture{
		Asset: Asset{
			Name:         name,
			Type:         kind,
			Source:       "/" + name + ".zip",
			Destination:  "/" + name,
			Dependencies: dependencies,
			UnpackedSize: uint64(len(contents)),
			Files:        []File{{File: "/file.txt", Checksum: checksum(contents)}},
		},
		contents: contents,
	}
}

// file returns where the asset's file is installed.
func (f fixture) file() string {
	return f.Name + "/file.txt"
}

// repository stands in for a server that hosts a repository.
type repository struct {
	*httptest.Server
	t         *testing.T
	mu        sync.Mutex
	files     map[string][]byte
	// A file that never arrives the next time it's requested, and a channel that's closed when it is.
	stalled   string
	requested chan struct{}
}

func newRepository(t *testing.T) *repository {
	r := &repository{t: t, files: map[string][]byte{}}
	r.Server = httptest.NewServer(r)
	t.Cleanup(r.Close)
	return r
}

func (r *repository) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	r.mu.Lock()
	contents, found := r.files[request.URL.Path]
	stalled := request.URL.Path == r.stalled
	if stalled {
		r.stalled = ""
		close(r.requested)
	}
	r.mu.Unlock()

	switch {
		case stalled:
			<-request.Context().Done()

		case found:
			_, _ = response.Write(contents)

		default:
			http.NotFound(response, request)
	}
}

func (r *repository) host(path string, contents []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.files[path] = contents
}

// hostJSON hosts the JSON encoding of a manifest or an asset.
func (r *repository) hostJSON(path string, value any) {
	r.t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		r.t.Fatalf("encode %s: %v", path, err)
	}
	r.host(path, encoded)
}

// publish hosts a version of the game that's made up of the given assets.
func (r *repository) publish(version uint32, published ...fixture) {
	r.t.Helper()
	manifest := Manifest{Version: version}
	for _, asset := range published {
		archive := zipFiles(r.t, map[string]string{"file.txt": asset.contents})
		asset.PackedSize = uint64(len(archive))
		r.host(asset.Source, archive)
		manifest.Assets = append(manifest.Assets, asset.Asset)
	}
	r.hostJSON("/manifest.json", manifest)
}

// withdraw stops hosting an asset's archive, though the manifest still lists it.
func (r *repository) withdraw(asset fixture) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.files, asset.Source)
}

// stall has an asset's archive never arrive the next time it's requested, and returns a channel
// that's closed when it is.
func (r *repository) stall(asset fixture) <-chan struct{} {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stalled = asset.Source
	r.requested = make(chan struct{})
	return r.requested
}

// publishUtilities hosts the installation utilities, with the given program as the CLI.
func (r *repository) publishUtilities(cli string) {
	r.t.Helper()
	contents := map[string]string{}
	listed := Asset{}
	for _, file := range config.INSTALLATION_UTILITIES.Files {
		contents[file.File] = SCRIPT
		if file.File == config.CLI_NAME {
			contents[file.File] = cli
		}
		listed.Files = append(listed.Files, File{File: file.File, Checksum: checksum(contents[file.File])})
	}
	r.host(config.INSTALLATION_UTILITIES.Source, zipFiles(r.t, contents))
	r.hostJSON(config.UTILITIES_CHECKSUMS_SOURCE, listed)
}

func checksum(contents string) string {
	sum := sha256.Sum256([]byte(contents))
	return hex.EncodeToString(sum[:])
}

// zipFiles archives the given files, all of them executable.
func zipFiles(t *testing.T, files map[string]string) []byte {
	t.Helper()
	archive := bytes.Buffer{}
	writer := zip.NewWriter(&archive)
	for name, contents := range files {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		header.SetMode(os.FileMode(0755))
		entry, err := writer.CreateHeader(header)
		if err == nil {
			_, err = entry.Write([]byte(contents))
		}
		if err != nil {
			t.Fatalf("archive %s: %v", name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("finish an archive: %v", err)
	}
	return archive.Bytes()
}
