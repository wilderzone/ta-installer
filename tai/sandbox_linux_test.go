package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"

	"wilderzone.org/tai/internal/config"
)

// PACKAGED_FILES has a file from each of the packages that TAI looks after itself.
var PACKAGED_FILES = []string{"Installer/play", "Runtime/umu/umu-run"}

// enterSandbox points everything outside the installation at the given home.
func enterSandbox(home string) {
	os.Setenv("HOME", home)
	// The user's own settings would point some of it elsewhere.
	for _, variable := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_DESKTOP_DIR"} {
		os.Unsetenv(variable)
	}
}

// cleanSandbox does nothing here: everything in a sandbox is in the test's temp directory.
func cleanSandbox(home string) {}

// publishRuntime hosts a compatibility layer.
func (r *repository) publishRuntime() {
	archive := bytes.Buffer{}
	compressor := gzip.NewWriter(&archive)
	writer := tar.NewWriter(compressor)
	// Writing to memory can't fail.
	_ = writer.WriteHeader(&tar.Header{Name: "umu/umu-run", Typeflag: tar.TypeReg, Mode: 0755, Size: int64(len(SCRIPT))})
	_, _ = writer.Write([]byte(SCRIPT))
	_ = writer.Close()
	_ = compressor.Close()
	r.host(config.COMPATIBILITY_RUNTIME.Source, archive.Bytes())
	r.hostJSON(config.RUNTIME_CHECKSUMS_SOURCE, Asset{Files: []File{{File: "umu/umu-run", Checksum: checksum(SCRIPT)}}})
}
