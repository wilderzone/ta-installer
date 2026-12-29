package files

import (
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
