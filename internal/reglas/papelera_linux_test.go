package reglas

import (
	"testing"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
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
	if r := limpieza.Clean(it); r.Error != "" {
		t.Fatalf("%+v", r)
	}
	if sistema.Exists(tr+"/files/viejo.pdf") || sistema.Exists(tr+"/files/proyecto") || sistema.Exists(tr+"/info/viejo.pdf.trashinfo") {
		t.Fatal("no vació la papelera")
	}
	if !sistema.Exists(tr+"/files/nuevo.pdf") || !sistema.Exists(tr+"/info/nuevo.pdf.trashinfo") {
		t.Fatal("borró algo que no estaba en la lista")
	}
}
