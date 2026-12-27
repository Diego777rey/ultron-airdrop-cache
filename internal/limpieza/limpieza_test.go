package limpieza

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

func TestNavegadorAbierto(t *testing.T) {
	d := t.TempDir()
	u := &sistema.Usage{}
	u.Add(sistema.Proc{Name: "Chrome.exe"})
	a, b := &Item{Path: d, Root: d, Proc: "chrome", Selected: true}, &Item{Path: d, Root: d, Proc: "firefox", Selected: true}
	block(a, u)
	block(b, u)
	if a.Blocked == "" || a.Selected || b.Blocked != "" {
		t.Fatalf("%+v %+v", a, b)
	}
}

// Un archivo abierto en la carpeta temporal no bloquea el resto.
func TestTemporalEnUsoParcial(t *testing.T) {
	h := t.TempDir()
	for _, d := range []string{"usada", "vieja"} {
		os.MkdirAll(filepath.Join(h, "tmp", d), 0o755)
		os.WriteFile(filepath.Join(h, "tmp", d, "x"), make([]byte, 10), 0o644)
	}
	u := &sistema.Usage{Open: []string{filepath.Join(h, "tmp", "usada", "x")}}
	it := &Item{Path: filepath.Join(h, "tmp"), Root: filepath.Join(h, "tmp"), Contents: true, OlderThan: time.Hour}
	(&Scanner{Now: time.Now().AddDate(0, 0, 1)}).measureItem(it, u)
	block(it, u)
	if it.Blocked != "" || len(it.children) != 1 || filepath.Base(it.children[0].path) != "vieja" {
		t.Fatalf("%q %+v", it.Blocked, it.children)
	}
}
