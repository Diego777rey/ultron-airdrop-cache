package sistema

import (
	"regexp"
	"runtime"
	"strings"
)

type Proc struct {
	Name, Cwd, Cmd string
}

// Usage es una foto de los programas abiertos.
type Usage struct {
	Open        []string        // archivos y carpetas abiertos por cualquier programa
	Dev         []Proc          // node, java, etc.
	Names       map[string]bool // nombres en minúscula, sin .exe
	JavaRunning bool
	Unknown     bool // no se pudo leer la lista de procesos
}

// MarcaPerfil distingue la ventana de la aplicación del navegador del usuario.
const MarcaPerfil = "ultron-ventana-"

var reDev = regexp.MustCompile(`(?i)^(java|javaw|node|nodejs|bun|deno|electron|esbuild|cargo|rustc|gradle|mvn|ng|python[\d.]*)(\.exe)?$`)

func (u *Usage) Add(p Proc) {
	if u.Names == nil {
		u.Names = map[string]bool{}
	}
	// Los procesos auxiliares del navegador y nuestra propia ventana no cuentan.
	if !strings.Contains(p.Cmd, "--type=") && !strings.Contains(p.Cmd, MarcaPerfil) {
		u.Names[strings.TrimSuffix(strings.ToLower(p.Name), ".exe")] = true
	}
	if !reDev.MatchString(p.Name) {
		return
	}
	u.Dev = append(u.Dev, p)
	if strings.HasPrefix(strings.ToLower(p.Name), "java") {
		u.JavaRunning = true
	}
}

// mentions dice si el comando nombra dir (y no otra carpeta de nombre parecido).
func mentions(cmd, dir string) bool {
	if runtime.GOOS == "windows" {
		cmd, dir = strings.ToLower(strings.ReplaceAll(cmd, "/", `\`)), strings.ToLower(dir)
	}
	for from := 0; ; {
		i := strings.Index(cmd[from:], dir)
		if i < 0 {
			return false
		}
		end := from + i + len(dir)
		if end == len(cmd) || !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._-", rune(cmd[end])) {
			return true
		}
		from = end
	}
}

func (u *Usage) InUse(path, root string) string {
	for _, p := range u.Dev {
		if (p.Cwd != "" && Under(p.Cwd, root)) || mentions(p.Cmd, root) {
			return "En uso por " + p.Name + ": cerralo y volvé a analizar"
		}
	}
	for _, o := range u.Open {
		if Under(o, path) {
			return "En uso por un programa abierto"
		}
	}
	return ""
}
