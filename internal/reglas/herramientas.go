package reglas

import (
	"os"
	"path/filepath"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
)

type cache struct {
	name, path string
	sel        bool
	note       string
}

func herramientas(e limpieza.Entorno) (out []*limpieza.Item) {
	gradle := os.Getenv("GRADLE_USER_HOME")
	if gradle == "" {
		gradle = filepath.Join(e.Home, ".gradle")
	}
	for _, c := range append([]cache{
		{"Gradle", filepath.Join(gradle, "caches"), true, seDescarga},
		{"Maven (repositorio local)", filepath.Join(e.Home, ".m2", "repository"), false,
			"Puede tener librerías propias instaladas con mvn install que no se vuelven a bajar"},
	}, cachesDeHerramientas(e.Home)...) {
		out = append(out, limpieza.Fija(limpieza.CatUsuario, c.name, c.path, c.sel, c.note))
	}
	return
}
