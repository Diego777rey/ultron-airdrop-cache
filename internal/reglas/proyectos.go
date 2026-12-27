package reglas

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
)

// reconocer reconoce una carpeta regenerable por su nombre Y por los
// archivos que tiene al lado. El nombre solo nunca alcanza.
func reconocer(name string, sib limpieza.Nombres) (label string, needsIdle, ok bool) {
	js := sib["package.json"]
	gradle := sib.Any("build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts")
	switch name {
	case ".angular":
		return "Caché de Angular", false, sib["angular.json"]
	case "node_modules":
		return "Dependencias de Node", true, js
	case "target":
		if sib["pom.xml"] {
			return "Compilación de Maven", true, true
		}
		return "Compilación de Rust", true, sib["Cargo.toml"]
	case "build":
		return "Compilación de Gradle", true, gradle
	case ".gradle":
		return "Caché de Gradle del proyecto", false, gradle
	case "dist":
		return "Compilación web", true, js
	case ".next", ".nuxt":
		return map[string]string{".next": "Compilación de Next", ".nuxt": "Compilación de Nuxt"}[name], true, js
	case ".turbo", ".parcel-cache":
		return "Caché de " + name[1:], false, js
	}
	return "", false, false
}

var regenerables = []string{".angular", "node_modules", "target", "build", ".gradle", "dist", ".next", ".nuxt", ".turbo", ".parcel-cache"}

func proyectos(c limpieza.Carpeta) (out []*limpieza.Item) {
	for _, name := range regenerables {
		if !c.Nombres[name] {
			continue
		}
		label, idle, ok := reconocer(name, c.Nombres)
		if !ok {
			continue
		}
		it := &limpieza.Item{Cat: limpieza.CatProyecto, Name: label + " · " + filepath.Base(c.Dir), Path: filepath.Join(c.Dir, name),
			Root: c.Root(), NeedsIdle: idle, Selected: true, GitDir: c.GitRoot}
		if name == ".angular" {
			it.Path = filepath.Join(it.Path, "cache")
		}
		if idle {
			it.Cat = limpieza.CatBuild
		}
		it.Check = func() error {
			now := limpieza.Nombres{}
			es, _ := os.ReadDir(c.Dir)
			for _, e := range es {
				now[e.Name()] = true
			}
			if _, _, ok := reconocer(name, now); !ok {
				return errors.New("el proyecto cambió desde el análisis")
			}
			return nil
		}
		// Un programa instalado también puede traer package.json y node_modules.
		if c.GitRoot == "" {
			if name == "node_modules" && !c.Nombres.Any("package-lock.json", "yarn.lock", "pnpm-lock.yaml", "bun.lock", "bun.lockb") {
				it.Selected, it.Manual, it.Note = false, true, "Puede ser parte de un programa instalado: revisalo antes de borrar"
			} else if name != "node_modules" && idle {
				it.Selected, it.Manual, it.Note = false, true, "El proyecto no usa git: confirmá que sea regenerable"
			}
		}
		out = append(out, it)
	}
	return
}
