package reglas

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

// miniaturas ofrece las que guarda el Explorador. Las tiene abiertas, así que
// para borrarlas suele hacer falta reiniciarlo: por eso nunca viene marcado.
func miniaturas(home string) *limpieza.Item {
	dir := filepath.Join(sistema.LocalAppData(home), "Microsoft", "Windows", "Explorer")
	it := &limpieza.Item{Cat: limpieza.CatSistema, Name: "Miniaturas de imágenes", Path: dir, Size: pesoMiniaturas(dir), IdleDays: -1, Manual: true,
		Note: "Cierra y vuelve a abrir el Explorador: no lo hagas mientras copiás archivos"}
	it.Run = func() error {
		antes := pesoMiniaturas(dir)
		borrarMiniaturas(dir)
		// Windows lo vuelve a abrir solo, a veces antes de que se termine de borrar.
		for i := 0; i < 3 && pesoMiniaturas(dir) >= limpieza.MinSize && sistema.Snapshot().Names["explorer"]; i++ {
			reiniciarExplorador(func() { borrarMiniaturas(dir) })
		}
		it.Size = max(0, antes-pesoMiniaturas(dir))
		if it.Size == 0 && antes > 0 {
			return errors.New("las está usando otro programa, no se borró nada")
		}
		return nil
	}
	return it
}

func archivosMiniaturas(dir string) (out []string) {
	for _, g := range []string{"thumbcache_*.db", "iconcache_*.db"} {
		m, _ := filepath.Glob(filepath.Join(dir, g))
		out = append(out, m...)
	}
	return
}

func pesoMiniaturas(dir string) (n int64) {
	for _, f := range archivosMiniaturas(dir) {
		x, _ := limpieza.Measure(f)
		n += x
	}
	return
}

func borrarMiniaturas(dir string) {
	for _, f := range archivosMiniaturas(dir) {
		os.Remove(f)
	}
}

// reiniciarExplorador ejecuta f con el Explorador cerrado y se asegura de que
// vuelva: sin él no hay escritorio ni barra de tareas.
func reiniciarExplorador(f func()) {
	c := exec.Command("taskkill", "/F", "/IM", "explorer.exe", "/FI", "USERNAME eq "+os.Getenv("USERNAME"))
	sistema.HideWindow(c)
	c.Run()
	for range 10 {
		f()
		time.Sleep(100 * time.Millisecond)
	}
	for range 20 {
		if sistema.Snapshot().Names["explorer"] {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe")).Start()
}
