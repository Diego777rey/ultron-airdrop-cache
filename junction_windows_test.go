package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNoSigueJunctions(t *testing.T) {
	h := env(t)
	put(t, h+"/importante/doc", 10)
	put(t, h+"/c/x", 10)
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(h, "c", "j"), filepath.Join(h, "importante")).CombinedOutput(); err != nil {
		t.Skip("sin junctions: ", string(out))
	}
	if err := removeTree(filepath.Join(h, "c")); err != nil {
		t.Fatal(err)
	}
	if exists(h+"/c") || !exists(h+"/importante/doc") {
		t.Fatal("no borró la carpeta o siguió el junction")
	}
}
