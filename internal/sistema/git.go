package sistema

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// GitRootOf busca el repositorio que contiene a dir.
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

// Git ejecuta git sin modificar el repositorio: ni refresca el índice ni
// ejecuta el fsmonitor que tenga configurado.
func Git(dir string, args ...string) (string, int) {
	c := exec.Command("git", append([]string{"--no-optional-locks", "-c", "core.fsmonitor=false", "-C", dir}, args...)...)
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

// GitAdminDir devuelve dónde guarda git los datos de dir: dir/.git o, en un
// worktree, la carpeta a la que apunta su archivo .git.
func GitAdminDir(dir string) string {
	p := filepath.Join(dir, ".git")
	if IsRealDir(p) {
		return p
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return leerRuta(strings.TrimPrefix(string(b), "gitdir:"), dir)
}

func leerRuta(s, base string) string {
	s = filepath.FromSlash(strings.TrimSpace(s))
	if s != "" && !filepath.IsAbs(s) {
		s = filepath.Join(base, s)
	}
	return s
}

// Worktree es una copia de trabajo creada con git worktree add.
type Worktree struct {
	Dir   string
	Admin string // .git/worktrees/<nombre> del repositorio principal
}

// Worktrees lista los de repo. Solo devuelve los que apuntan de vuelta a este
// repositorio: una copia del repo conserva la lista, pero no es la dueña.
func Worktrees(repo string) (out []Worktree) {
	base := filepath.Join(repo, ".git", "worktrees")
	es, _ := os.ReadDir(base)
	for _, e := range es {
		admin := filepath.Join(base, e.Name())
		b, err := os.ReadFile(filepath.Join(admin, "gitdir"))
		if err != nil {
			continue
		}
		dir := filepath.Dir(leerRuta(string(b), admin))
		if IsRealDir(dir) && MismaCarpeta(GitAdminDir(dir), admin) {
			out = append(out, Worktree{dir, admin})
		}
	}
	return
}

func MismaCarpeta(a, b string) bool {
	x, e1 := os.Stat(a)
	y, e2 := os.Stat(b)
	return e1 == nil && e2 == nil && os.SameFile(x, y)
}
