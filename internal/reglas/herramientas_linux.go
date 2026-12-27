package reglas

import (
	"path/filepath"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

func cachesDeHerramientas(home string) []cache {
	c := sistema.CacheDir(home)
	j := filepath.Join
	return []cache{
		{"npm", j(home, ".npm", "_cacache"), true, seDescarga},
		{"Yarn", j(c, "yarn"), true, seDescarga},
		{"pip", j(c, "pip"), true, seDescarga},
		{"Compilador de Go", j(c, "go-build"), true, ""},
		{"TypeScript", j(c, "typescript"), true, seDescarga},
		{"node-gyp", j(c, "node-gyp"), true, seDescarga},
		{"Electron", j(c, "electron"), true, seDescarga},
		{"electron-builder", j(c, "electron-builder"), true, seDescarga},
		{"Navegadores de Playwright", j(c, "ms-playwright"), false, "Vas a tener que reinstalarlos con npx playwright install"},
		{"Miniaturas de imágenes", j(c, "thumbnails"), true, ""},
		{"Paquetes de dnf del usuario", j(c, "libdnf5"), true, seDescarga},
	}
}

func dirNpx(home string) string { return filepath.Join(home, ".npm", "_npx") }
