package reglas

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

// Toca el Windows real: solo corre en las máquinas descartables de GitHub.
func TestVaciarWindowsUpdate(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("solo en GitHub Actions")
	}
	dir := filepath.Join(os.Getenv("SystemRoot"), "SoftwareDistribution", "Download")
	put(t, filepath.Join(dir, "prueba", "x"), 10)
	if err := sistema.Elevated(vaciarUpdate); err != nil {
		t.Fatal(err)
	}
	if sistema.Exists(filepath.Join(dir, "prueba")) || !sistema.IsRealDir(dir) {
		t.Fatal("no la vació, o borró la carpeta")
	}
	if sistema.Elevated("exit 3") == nil {
		t.Fatal("un error debe informarse")
	}
}
