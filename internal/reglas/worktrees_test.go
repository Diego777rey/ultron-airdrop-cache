package reglas

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

func run(t *testing.T, dir string, args ...string) {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "core.autocrlf=false"}, args...)...)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %s", args, out)
	}
}

// repoConRemoto deja h/repo con un commit ya subido a h/remoto.git.
func repoConRemoto(t *testing.T, h string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("sin git")
	}
	repo := filepath.Join(h, "repo")
	run(t, h, "init", "-q", "--bare", "remoto.git")
	run(t, h, "init", "-q", "-b", "main", "repo")
	put(t, repo+"/package.json", 2)
	put(t, repo+"/grande.txt", mb2)
	os.WriteFile(repo+"/.gitignore", []byte("node_modules\n.env\n.claude\n"), 0o644)
	run(t, repo, "add", ".")
	run(t, repo, "commit", "-qm", "uno")
	run(t, repo, "remote", "add", "origin", filepath.Join(h, "remoto.git"))
	run(t, repo, "push", "-q", "origin", "main")
	return repo
}

func enUnMes() time.Time { return time.Now().AddDate(0, 1, 0) }

func TestWorktreeDeAgenteSinTrabajoPendiente(t *testing.T) {
	h := env(t)
	repo := repoConRemoto(t, h)
	run(t, repo, "worktree", "add", "-q", "-b", "tarea", ".claude/worktrees/tarea")
	run(t, repo, "worktree", "add", "-q", "-b", "mia", "../mia")
	put(t, repo+"/.claude/worktrees/tarea/node_modules/a/i.js", mb2)

	const w = "repo/.claude/worktrees/tarea"
	if it := scanAt(h, 0, time.Now())[w]; it == nil || it.Selected {
		t.Fatalf("uno de hoy no debe venir marcado: %+v", it)
	}
	m := scanAt(h, 0, enUnMes())
	it := m[w]
	if it == nil || !it.Selected {
		t.Fatalf("uno viejo y limpio debe venir marcado: %+v", it)
	}
	if m[w+"/node_modules"] != nil {
		t.Error("sus dependencias se cuentan dos veces")
	}
	if u := m["mia"]; u == nil || u.Selected || !u.Manual || u.Blocked != "" {
		t.Errorf("el que creó una persona va sin marcar: %+v", u)
	}
	if r := limpieza.Clean(it); r.Error != "" || r.Freed < mb2 {
		t.Fatalf("%+v", r)
	}
	if sistema.Exists(it.Path) {
		t.Fatal("no lo borró")
	}
	run(t, repo, "rev-parse", "--verify", "refs/heads/tarea") // la rama sigue
	if len(sistema.Worktrees(repo)) != 1 {
		t.Fatal("git lo sigue registrando, o se perdió el otro")
	}
}

// Nada de esto se puede borrar, aunque la app lo haya visto limpio antes.
func TestWorktreeConAlgoQuePerder(t *testing.T) {
	casos := map[string]func(t *testing.T, repo, w string){
		"archivo nuevo":     func(t *testing.T, _, w string) { put(t, w+"/nuevo.txt", 5) },
		"archivo cambiado":  func(t *testing.T, _, w string) { put(t, w+"/grande.txt", 5) },
		"archivo borrado":   func(t *testing.T, _, w string) { os.Remove(w + "/grande.txt") },
		"cambio en staging": func(t *testing.T, _, w string) { put(t, w+"/s.txt", 5); run(t, w, "add", "s.txt") },
		"env ignorado":      func(t *testing.T, _, w string) { put(t, w+"/.env", 5) },
		"cambio escondido": func(t *testing.T, _, w string) {
			run(t, w, "update-index", "--assume-unchanged", "grande.txt")
			put(t, w+"/grande.txt", 5)
		},
		"commit sin subir": func(t *testing.T, _, w string) { run(t, w, "commit", "-q", "--allow-empty", "-m", "dos") },
		"commit suelto": func(t *testing.T, _, w string) {
			run(t, w, "checkout", "-q", "--detach")
			run(t, w, "commit", "-q", "--allow-empty", "-m", "dos")
		},
		"bloqueado": func(t *testing.T, repo, w string) { run(t, repo, "worktree", "lock", w) },
	}
	for name, romper := range casos {
		t.Run(name, func(t *testing.T) {
			h := env(t)
			repo := repoConRemoto(t, h)
			w := repo + "/.claude/worktrees/tarea"
			run(t, repo, "worktree", "add", "-q", "-b", "tarea", ".claude/worktrees/tarea")
			antes := scanAt(h, 0, enUnMes())["repo/.claude/worktrees/tarea"]
			if antes == nil || !antes.Selected {
				t.Fatalf("debía empezar limpio: %+v", antes)
			}
			romper(t, repo, w)
			if it := scanAt(h, 0, enUnMes())["repo/.claude/worktrees/tarea"]; it != nil && (it.Blocked == "" || it.Selected) {
				t.Errorf("lo ofrece: %+v", it)
			}
			if r := limpieza.Clean(antes); r.Error == "" || !sistema.Exists(w+"/package.json") {
				t.Fatalf("LO BORRÓ: %+v", r)
			}
		})
	}
}

func TestCopiaDelRepoNoEsDuenia(t *testing.T) {
	h := env(t)
	repo := repoConRemoto(t, h)
	run(t, repo, "worktree", "add", "-q", "-b", "tarea", ".claude/worktrees/tarea")
	if err := os.CopyFS(h+"/copia", os.DirFS(repo)); err != nil {
		t.Fatal(err)
	}
	if w := sistema.Worktrees(h + "/copia"); len(w) != 0 {
		t.Fatalf("la copia se adueñó de %+v", w)
	}
}

func TestAgentesNoPierdenConversaciones(t *testing.T) {
	h := env(t)
	cursor := filepath.Join(sistema.ConfigDir(h), "Cursor")
	propios := []string{cursor + "/User/globalStorage/state.vscdb", cursor + "/snapshots/x", h + "/.claude/projects/a.jsonl", h + "/.local/share/claude/versions/2.0.2"}
	for _, f := range append(propios, cursor+"/CachedData/x", h+"/.local/share/claude/versions/2.0.1") {
		put(t, f, mb2)
	}
	viejo := time.Now().AddDate(0, 0, -5)
	os.Chtimes(h+"/.local/share/claude/versions/2.0.1", viejo, viejo)
	for _, it := range scanAt(h, 0, enUnMes()) {
		if it.Selected {
			if r := limpieza.Clean(it); r.Error != "" {
				t.Errorf("%+v", r)
			}
		}
	}
	for _, f := range propios {
		if !sistema.Exists(f) {
			t.Errorf("BORRÓ %s", f)
		}
	}
	for _, f := range []string{cursor + "/CachedData", h + "/.local/share/claude/versions/2.0.1"} {
		if sistema.Exists(f) {
			t.Errorf("no borró %s", f)
		}
	}
}

// Cursor los crea fuera del repositorio, en una carpeta oculta del usuario.
func TestWorktreeDeCursor(t *testing.T) {
	h := env(t)
	repo := repoConRemoto(t, h)
	run(t, repo, "worktree", "add", "-q", "--detach", filepath.Join(h, ".cursor", "worktrees", "repo", "a1b"))
	if it := scanAt(h, 0, enUnMes())[".cursor/worktrees/repo/a1b"]; it == nil || !it.Selected {
		t.Fatalf("debe venir marcado: %+v", it)
	}
}
