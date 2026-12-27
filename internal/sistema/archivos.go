// Package sistema junta lo que depende del sistema operativo: archivos, discos,
// procesos y permisos. No sabe nada de limpieza.
package sistema

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func Exists(p string) bool { _, err := os.Lstat(p); return err == nil }

func IsRealDir(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.IsDir()
}

// Under dice si p es dir o está dentro de dir.
func Under(p, dir string) bool {
	if runtime.GOOS == "windows" {
		p, dir = strings.ToLower(p), strings.ToLower(dir)
	}
	if p == dir {
		return true
	}
	return strings.HasPrefix(p, strings.TrimSuffix(dir, string(filepath.Separator))+string(filepath.Separator))
}

func Newest(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
