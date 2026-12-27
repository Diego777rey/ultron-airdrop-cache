package reglas

import (
	"path/filepath"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

func cachesDeHerramientas(home string) []cache {
	l := sistema.LocalAppData(home)
	j := filepath.Join
	return []cache{
		{"npm", j(l, "npm-cache", "_cacache"), true, seDescarga},
		{"Yarn", j(l, "Yarn", "Cache"), true, seDescarga},
		{"pip", j(l, "pip", "cache"), true, seDescarga},
		{"Compilador de Go", j(l, "go-build"), true, ""},
		{"node-gyp", j(l, "node-gyp", "Cache"), true, seDescarga},
		{"Electron", j(l, "electron", "Cache"), true, seDescarga},
		{"electron-builder", j(l, "electron-builder", "Cache"), true, seDescarga},
		{"Navegadores de Playwright", j(l, "ms-playwright"), false, "Vas a tener que reinstalarlos con npx playwright install"},
	}
}

func dirNpx(home string) string {
	return filepath.Join(sistema.LocalAppData(home), "npm-cache", "_npx")
}
