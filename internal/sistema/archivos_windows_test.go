package sistema

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNoSigueJunctions(t *testing.T) {
	h := t.TempDir()
	for _, f := range []string{"importante/doc", "c/x"} {
		p := filepath.Join(h, filepath.FromSlash(f))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(h, "c", "j"), filepath.Join(h, "importante")).CombinedOutput(); err != nil {
		t.Skip("sin junctions: ", string(out))
	}
	if err := RemoveTree(filepath.Join(h, "c")); err != nil {
		t.Fatal(err)
	}
	if Exists(h+"/c") || !Exists(h+"/importante/doc") {
		t.Fatal("no borró la carpeta o siguió el junction")
	}
}
