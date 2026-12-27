package reglas

import (
	"path/filepath"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

// cachesDeNavegadores: en Windows la caché está dentro del perfil, así que se toman
// solo esas subcarpetas.
func cachesDeNavegadores(home string) []navegador {
	l := sistema.LocalAppData(home)
	var out []navegador
	add := func(name, proc string, pattern ...string) {
		m, _ := filepath.Glob(filepath.Join(append([]string{l}, pattern...)...))
		for _, p := range m {
			out = append(out, navegador{name, p, proc})
		}
	}
	for _, d := range []string{"Cache", "Code Cache", "GPUCache"} {
		add("Google Chrome", "chrome", "Google", "Chrome", "User Data", "*", d)
		add("Microsoft Edge", "msedge", "Microsoft", "Edge", "User Data", "*", d)
		add("Brave", "brave", "BraveSoftware", "Brave-Browser", "User Data", "*", d)
	}
	add("Firefox", "firefox", "Mozilla", "Firefox", "Profiles", "*", "cache2")
	return out
}
