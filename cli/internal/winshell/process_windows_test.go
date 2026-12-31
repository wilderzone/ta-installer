package winshell

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The game can be installed anywhere, and the temp directory's path has the user's name in it.
func TestRunScriptCopesWithAnyPath(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "Jürgen's Игры (100% & more)")
	target := filepath.Join(directory, "target")
	if err := os.MkdirAll(target, os.FileMode(0755)); err != nil {
		t.Fatalf("create the target: %v", err)
	}
	t.Setenv("TMP", directory)

	if err := RunScript("tai-test", fmt.Sprintf(`rmdir "%s"`, target)); err != nil {
		t.Fatalf("run the script: %v", err)
	}
	// Once it's done, both the target and the script itself are gone.
	for range 100 {
		if entries, err := os.ReadDir(directory); err == nil && len(entries) == 0 {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Error("the script didn't remove its target and itself")
}
