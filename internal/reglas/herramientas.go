package reglas

import (
	"os"
	"path/filepath"
	"time"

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
	// Se borra solo lo que lleva un tiempo quieto: lo de adentro puede estar en uso.
	viejo := func(name, path string, age time.Duration, note string) {
		it := limpieza.Fija(limpieza.CatUsuario, name, path, true, note)
		it.Contents, it.OlderThan = true, age
		out = append(out, it)
	}
	viejo("Programas bajados con npx", dirNpx(e.Home), 7*24*time.Hour, seDescarga)
	viejo("Instaladores ya usados de SDKMAN", filepath.Join(e.Home, ".sdkman", "tmp"), 24*time.Hour, "")
	viejo("Descargas de nvm", filepath.Join(e.Home, ".nvm", ".cache"), 24*time.Hour, seDescarga)
	return
}
