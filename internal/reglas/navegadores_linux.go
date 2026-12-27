package reglas

import (
	"path/filepath"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

// cachesDeNavegadores: en Linux ~/.cache solo tiene caché; el perfil está en ~/.config.
func cachesDeNavegadores(home string) []navegador {
	c := sistema.CacheDir(home)
	return []navegador{
		{"Google Chrome", filepath.Join(c, "google-chrome"), "chrome"},
		{"Chromium", filepath.Join(c, "chromium"), "chromium"},
		{"Brave", filepath.Join(c, "BraveSoftware"), "brave"},
		{"Microsoft Edge", filepath.Join(c, "microsoft-edge"), "msedge"},
		{"Firefox", filepath.Join(c, "mozilla"), "firefox"},
	}
}
