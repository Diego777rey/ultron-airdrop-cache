package limpieza

import (
	"io/fs"
	"path/filepath"
	"regexp"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

var reDocumento = regexp.MustCompile(`(?i)\.(docx?|xlsx?|pptx?|od[tsp]|pdf|csv|psd|ai|kdbx|bak|dump|sqlite3?|db|pem|p12|pfx|jks|keystore)$`)

// Documento devuelve el nombre del primer documento o archivo de datos que
// encuentra en dir, o "" si no hay.
func Documento(dir string) (name string) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && reDocumento.MatchString(d.Name()) {
			name = d.Name()
			return filepath.SkipAll
		}
		return nil
	})
	return
}

// docCheck no preselecciona una compilación que tenga documentos adentro:
// alguien pudo haber guardado ahí algo que no se regenera.
func docCheck(it *Item) {
	if it.Cat != CatBuild || filepath.Base(it.Path) == "node_modules" {
		return
	}
	if d := Documento(it.Path); d != "" {
		it.Selected, it.Manual, it.Note = false, true, "Tiene documentos o datos adentro ("+d+"): revisala antes de borrar"
	}
}

// gitCheck evita borrar carpetas versionadas (hay repos que guardan dist/).
func gitCheck(it *Item) {
	if it.GitDir == "" || it.Blocked != "" {
		return
	}
	dir, name := filepath.Dir(it.Path), filepath.Base(it.Path)
	out, code := sistema.Git(dir, "ls-files", "-z", "--", name)
	switch {
	case code != 0:
		it.Selected, it.Manual, it.Note = false, true, "No se pudo consultar git: revisalo antes de borrar"
	case out != "":
		it.Blocked = "Tiene archivos guardados en git"
	default:
		if _, code := sistema.Git(dir, "check-ignore", "-q", "--", name); code != 0 {
			it.Selected, it.Manual, it.Note = false, true, "Git no la ignora: revisala antes de borrar"
		}
	}
}

func block(it *Item, u *sistema.Usage) {
	if it.Run != nil || it.Blocked != "" {
		return
	}
	// La carpeta temporal siempre está en uso: ahí se mira hijo por hijo.
	if why := u.InUse(it.Path, it.Root); why != "" && it.OlderThan == 0 {
		it.Blocked = why
	} else if it.Proc != "" && u.Names[it.Proc] {
		it.Blocked = "Cerrá el programa y volvé a analizar"
	} else if (it.Java || it.Remove != nil) && u.Unknown {
		it.Blocked = "No se pudo comprobar si está en uso"
	} else if it.Java && it.Filter != nil && u.JavaRunning {
		it.Blocked = "Hay un programa Java corriendo"
	} else if !sistema.Writable(filepath.Dir(it.Path)) || !sistema.Writable(it.Path) {
		it.Blocked = "Hace falta permiso de administrador"
	}
	if it.Blocked != "" {
		it.Selected = false
	}
}
