package reglas

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

// Editores basados en VS Code: todos guardan la caché en las mismas subcarpetas.
var editores = []struct{ dir, proc string }{
	{"Cursor", "cursor"}, {"Antigravity", "antigravity"}, {"Antigravity IDE", "antigravity-ide"},
	{"Windsurf", "windsurf"}, {"Code", "code"}, {"Code - Insiders", "code-insiders"}, {"VSCodium", "codium"},
}

// agentes limpia lo que dejan los agentes y sus editores. Nunca conversaciones,
// configuración ni extensiones.
func agentes(e limpieza.Entorno) (out []*limpieza.Item) {
	for _, ed := range editores {
		base := filepath.Join(sistema.ConfigDir(e.Home), ed.dir)
		for _, d := range []string{"Cache", "CachedData", "CachedExtensionVSIXs", "Code Cache", "GPUCache", "logs"} {
			it := limpieza.Fija(limpieza.CatAgentes, "Caché de "+ed.dir+" · "+d, filepath.Join(base, d), true, "")
			it.Proc = ed.proc
			out = append(out, it)
		}
	}
	it := limpieza.Fija(limpieza.CatAgentes, "Puntos de restauración de Cursor", filepath.Join(sistema.ConfigDir(e.Home), "Cursor", "snapshots"), false,
		"No vas a poder deshacer cambios viejos hechos por el agente")
	it.Proc = "cursor"
	out = append(out, it)

	share := filepath.Join(e.Home, ".local", "share")
	bin := filepath.Join(e.Home, ".local", "bin")
	for _, v := range []struct{ name, dir, link string }{
		{"Claude Code", filepath.Join(share, "claude", "versions"), filepath.Join(bin, "claude")},
		{"Cursor CLI", filepath.Join(share, "cursor-agent", "versions"), filepath.Join(bin, "cursor-agent")},
	} {
		if it := versionesViejas(v.name, v.dir, v.link); it != nil {
			out = append(out, it)
		}
	}
	return
}

// versionesViejas ofrece todas menos la que está en uso y la más nueva.
func versionesViejas(name, dir, link string) *limpieza.Item {
	es, _ := os.ReadDir(dir)
	keep := map[string]bool{}
	var newest time.Time
	last := ""
	for _, e := range es {
		if fi, err := e.Info(); err == nil && fi.ModTime().After(newest) {
			newest, last = fi.ModTime(), e.Name()
		}
	}
	if last == "" {
		return nil
	}
	keep[last] = true
	if p, err := filepath.EvalSymlinks(link); err == nil {
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			if rel, err := filepath.Rel(real, p); err == nil {
				keep[strings.Split(rel, string(filepath.Separator))[0]] = true
			}
		}
	}
	it := limpieza.Fija(limpieza.CatAgentes, "Versiones viejas de "+name, dir, true, "Se conserva la que usás")
	it.Contents, it.OlderThan = true, 24*time.Hour
	it.Filter = func(n string) bool { return !keep[n] }
	return it
}
