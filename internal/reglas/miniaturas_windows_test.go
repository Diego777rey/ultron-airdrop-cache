package reglas

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

func TestMiniaturasLibresNoReinicianNada(t *testing.T) {
	h := env(t)
	dir := filepath.Join(sistema.LocalAppData(h), "Microsoft", "Windows", "Explorer")
	put(t, filepath.Join(dir, "thumbcache_96.db"), mb2)
	put(t, filepath.Join(dir, "otra.db"), 10)
	it := miniaturas(h)
	if it.Selected || !it.Manual || it.Size < mb2 {
		t.Fatalf("%+v", it)
	}
	if r := limpieza.Clean(it); r.Error != "" || r.Freed < mb2 || pesoMiniaturas(dir) != 0 {
		t.Fatalf("%+v", r)
	}
	if !sistema.Exists(filepath.Join(dir, "otra.db")) {
		t.Fatal("borró un archivo ajeno")
	}
}

// Reinicia el Explorador: solo en las máquinas descartables de GitHub.
func TestExploradorVuelve(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("solo en GitHub Actions")
	}
	t.Logf("explorador abierto antes: %v", sistema.Snapshot().Names["explorer"])
	h := env(t)
	dir := filepath.Join(sistema.LocalAppData(h), "Microsoft", "Windows", "Explorer")
	p := filepath.Join(dir, "thumbcache_96.db")
	put(t, p, mb2)
	f, err := os.Open(p) // Go no comparte el borrado: queda trabado
	if err != nil {
		t.Fatal(err)
	}
	cerrado := false
	reiniciarExplorador(func() {
		if !cerrado { // el Explorador suelta el archivo al cerrarse
			f.Close()
			cerrado = true
		}
		borrarMiniaturas(dir)
	})
	if pesoMiniaturas(dir) != 0 {
		t.Error("no las borró")
	}
	for range 50 {
		if sistema.Snapshot().Names["explorer"] {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Error("EL EXPLORADOR NO VOLVIÓ")
}

func TestMiniaturasTrabadasAvisa(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("solo en GitHub Actions")
	}
	h := env(t)
	p := filepath.Join(sistema.LocalAppData(h), "Microsoft", "Windows", "Explorer", "thumbcache_96.db")
	put(t, p, mb2)
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if r := limpieza.Clean(miniaturas(h)); r.Error == "" || r.Freed != 0 {
		t.Fatalf("debía avisar: %+v", r)
	}
}
