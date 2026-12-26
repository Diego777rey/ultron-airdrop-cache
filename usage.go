package main

import (
	"regexp"
	"runtime"
	"strings"
)

type proc struct {
	name, cwd, cmd string
}

// usage es una foto de los programas abiertos.
type usage struct {
	open        []string        // archivos y carpetas abiertos por cualquier programa
	dev         []proc          // node, java, etc.
	names       map[string]bool // nombres en minúscula, sin .exe
	javaRunning bool
	unknown     bool // no se pudo leer la lista de procesos
}

var reDev = regexp.MustCompile(`(?i)^(java|javaw|node|nodejs|bun|deno|electron|esbuild|cargo|rustc|gradle|mvn|ng|python[\d.]*)(\.exe)?$`)

func (u *usage) add(p proc) {
	if u.names == nil {
		u.names = map[string]bool{}
	}
	// Los procesos auxiliares del navegador y nuestra propia ventana no cuentan.
	if !strings.Contains(p.cmd, "--type=") && !strings.Contains(p.cmd, marcaPerfil) {
		u.names[strings.TrimSuffix(strings.ToLower(p.name), ".exe")] = true
	}
	if !reDev.MatchString(p.name) {
		return
	}
	u.dev = append(u.dev, p)
	if strings.HasPrefix(strings.ToLower(p.name), "java") {
		u.javaRunning = true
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

func (u *usage) inUse(path, root string) string {
	for _, p := range u.dev {
		if (p.cwd != "" && under(p.cwd, root)) || mentions(p.cmd, root) {
			return "En uso por " + p.name + ": cerralo y volvé a analizar"
		}
	}
	for _, o := range u.open {
		if under(o, path) {
			return "En uso por un programa abierto"
		}
	}
	return ""
}
