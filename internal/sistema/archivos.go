// Package sistema junta lo que depende del sistema operativo: archivos, discos,
// procesos y permisos. No sabe nada de limpieza.
package sistema

import (
	"os"
	"os/exec"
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

func GitRootOf(dir string) string {
	for {
		if Exists(filepath.Join(dir, ".git")) {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			return ""
		}
		dir = up
	}
}

func Git(dir string, args ...string) (string, int) {
	c := exec.Command("git", append([]string{"-c", "core.fsmonitor=false", "-C", dir}, args...)...)
	HideWindow(c)
	out, err := c.Output()
	if err == nil {
		return string(out), 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return string(out), ee.ExitCode()
	}
	return "", -1
}
