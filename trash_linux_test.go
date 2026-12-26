package main

import (
	"testing"
	"time"
)

func TestPapelera(t *testing.T) {
	h := env(t)
	tr := h + "/.local/share/Trash"
	put(t, tr+"/files/viejo.pdf", mb2)
	put(t, tr+"/info/viejo.pdf.trashinfo", 10)
	put(t, tr+"/files/proyecto/src/main.ts", mb2)
	it := scanAt(h, 30, time.Now())[".local/share/Trash/files"]
	if it == nil || !it.Selected {
		t.Fatalf("la papelera debe venir marcada: %+v", it)
	}
	// Lo que se tira después del análisis no estaba en la lista: se conserva.
	put(t, tr+"/files/nuevo.pdf", 10)
	put(t, tr+"/info/nuevo.pdf.trashinfo", 10)
	if r := clean(it); r.Error != "" {
		t.Fatalf("%+v", r)
	}
	if exists(tr+"/files/viejo.pdf") || exists(tr+"/files/proyecto") || exists(tr+"/info/viejo.pdf.trashinfo") {
		t.Fatal("no vació la papelera")
	}
	if !exists(tr+"/files/nuevo.pdf") || !exists(tr+"/info/nuevo.pdf.trashinfo") {
		t.Fatal("borró algo que no estaba en la lista")
	}
}
