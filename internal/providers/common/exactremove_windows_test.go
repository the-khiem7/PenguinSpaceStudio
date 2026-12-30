//go:build windows

package common

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRemoveExactDirectoryRefusesJunction(t *testing.T) {
	base := t.TempDir()
	parent := filepath.Join(base, "registry")
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(parent, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	precious := filepath.Join(outside, "precious")
	if err := os.WriteFile(precious, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	junction := filepath.Join(parent, "src")
	if output, err := exec.Command("cmd", "/c", "mklink", "/J", junction, outside).CombinedOutput(); err != nil {
		t.Skipf("junction unavailable: %v %s", err, output)
	}
	if err := RemoveExactDirectory(parent, junction); err == nil {
		t.Fatal("a junction must be refused")
	}
	if _, err := os.Stat(precious); err != nil {
		t.Fatal("the junction target must survive")
	}
	if err := RemoveExactDirectory(parent, filepath.Join(base, "elsewhere", "src")); err == nil {
		t.Fatal("a path outside the parent must be refused")
	}
}
