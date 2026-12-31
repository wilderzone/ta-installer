package main

import (
	"os"
	"testing"

	"wilderzone.org/tai/internal/config"
)

func TestVerifyRestoresAMissingCompatibilityLayer(t *testing.T) {
	s := newSandbox(t)
	s.repo.publish(1, CORE)
	s.tai("install", "-y").expect(0, "INSTALL_SUCCESS")
	if err := os.RemoveAll(s.path(config.RUNTIME_DIRECTORY)); err != nil {
		t.Fatalf("remove the compatibility layer: %v", err)
	}

	// Without -y, it asks first.
	s.tai("verify").expect(1, "RUNTIME_MISSING", "ERROR")
	s.expectMissing(config.RUNTIME_DIRECTORY)

	// The game can't start without it, so failing to restore it can't pass either.
	s.cdn.host(config.COMPATIBILITY_RUNTIME.Source, []byte("nonsense"))
	s.tai("verify", "-y").expect(1, "RUNTIME_MISSING", "ERROR")

	s.cdn.publishRuntime()
	s.tai("verify", "-y").expect(0, "RUNTIME_REPAIRED", "INSTALL_VERIFIED")
	s.expectFile("Runtime/umu/umu-run", SCRIPT)
}
