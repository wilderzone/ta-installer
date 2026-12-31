package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChecksumKnownVector(t *testing.T) {
	// SHA-256 of "abc" is a well-known test vector.
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	got, err := Checksum(strings.NewReader("abc"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Errorf("checksum = %q, want %q", got, want)
	}
}

func TestAFailedReplacementLeavesTheOriginal(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "file.json")
	if err := WriteJSON(path, "original"); err != nil {
		t.Fatalf("write the original: %v", err)
	}

	// Neither of these can be written: a directory has no contents to copy, and a channel has no JSON.
	if Replace(t.TempDir(), path, os.FileMode(0644)) == nil || WriteJSON(path, make(chan int)) == nil {
		t.Error("got no error for a replacement that can't be written")
	}
	contents, err := os.ReadFile(path)
	if err != nil || string(contents) != "\"original\"\n" {
		t.Errorf("got %q (%v), want the original", contents, err)
	}
	if entries, err := os.ReadDir(directory); err != nil || len(entries) != 1 {
		t.Errorf("got %v (%v), want only the original", entries, err)
	}
}
