package reglas

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

// Días quieto que necesita el worktree de un agente para venir marcado.
const diasWorktree = 7

// Los agentes los crean en su propia carpeta oculta: .claude/worktrees/x,
// .codex/worktrees/x. Cualquier otro lo hizo una persona.
var reDeAgente = regexp.MustCompile(`[/\\]\.[a-z][\w-]*[/\\]worktrees[/\\]`)

func deAgente(dir string) bool {
	return reDeAgente.MatchString(dir) && !strings.Contains(filepath.ToSlash(dir), "/.git/")
}

// worktrees ofrece los que no tienen nada que se pueda perder. Se eliminan con
// git worktree remove, sin --force, y la rama siempre se conserva.
func worktrees(c limpieza.Carpeta) (out []*limpieza.Item) {
	if !c.Nombres[".git"] || !sistema.IsRealDir(filepath.Join(c.Dir, ".git")) {
		return
	}
	for _, w := range sistema.Worktrees(c.Dir) {
		it := &limpieza.Item{Cat: limpieza.CatAgentes, Name: "Worktree " + filepath.Base(w.Dir) + " · " + filepath.Base(c.Dir),
			Path: w.Dir, Root: w.Dir, Visitar: true, MinIdle: diasWorktree, Selected: true,
			Note: "Copia de trabajo sin cambios pendientes. La rama se conserva"}
		if !deAgente(w.Dir) {
			it.Selected, it.Manual, it.Note = false, true, "No lo creó un agente. "+it.Note
		}
		pierde, duda := revisarWorktree(w)
		it.Blocked = pierde
		if duda != "" {
			it.Selected, it.Manual, it.Note = false, true, duda
		}
		it.Check = func() error {
			if pierde, _ := revisarWorktree(w); pierde != "" {
				return errors.New(pierde)
			}
			return nil
		}
		it.Remove = func() error {
			// En Windows, si un programa lo tiene abierto, esto falla antes de borrar.
			prueba := w.Dir + ".ultron-prueba"
			if err := os.Rename(w.Dir, prueba); err != nil {
				return errors.New("está en uso, no se borró nada")
			}
			if err := os.Rename(prueba, w.Dir); err != nil {
				return errors.New("quedó renombrado como " + prueba)
			}
			if _, code := sistema.Git(c.Dir, "worktree", "remove", "--", w.Dir); code != 0 {
				return errors.New("git no quiso eliminarlo")
			}
			return nil
		}
		out = append(out, it)
	}
	return
}

// revisarWorktree busca cualquier cosa que se perdería al borrarlo. pierde lo
// bloquea; duda solo evita que venga marcado.
func revisarWorktree(w sistema.Worktree) (pierde, duda string) {
	if sistema.Exists(filepath.Join(w.Admin, "locked")) {
		return "Está bloqueado con git worktree lock", ""
	}
	for _, f := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "BISECT_LOG", "rebase-merge", "rebase-apply"} {
		if sistema.Exists(filepath.Join(w.Admin, f)) {
			return "Tiene una operación de git a medias", ""
		}
	}
	const sinGit = "No se pudo consultar git"
	out, code := sistema.Git(w.Dir, "status", "--porcelain=v1", "-z", "--no-renames", "--untracked-files=all", "--ignored=matching", "--ignore-submodules=none")
	if code != 0 {
		return sinGit, ""
	}
	for _, l := range strings.Split(out, "\x00") {
		if len(l) < 4 {
			continue
		}
		rel := strings.TrimSuffix(l[3:], "/")
		if l[:2] != "!!" {
			return "Tiene cambios sin guardar (" + rel + ")", ""
		}
		p := filepath.Join(w.Dir, filepath.FromSlash(rel))
		if !regenerable(p) {
			return "Tiene archivos propios que git ignora (" + rel + ")", ""
		}
		if filepath.Base(p) != "node_modules" && duda == "" {
			if d := limpieza.Documento(p); d != "" {
				duda = "Tiene documentos o datos en " + rel + " (" + d + "): revisalo antes de borrar"
			}
		}
	}
	// git status no muestra los cambios de los archivos marcados así.
	out, code = sistema.Git(w.Dir, "ls-files", "-v", "-z")
	if code != 0 {
		return sinGit, ""
	}
	for _, l := range strings.Split(out, "\x00") {
		if len(l) > 2 && (l[0] >= 'a' && l[0] <= 'z' || l[0] == 'S' && sistema.Exists(filepath.Join(w.Dir, filepath.FromSlash(l[2:])))) {
			return "Tiene archivos que git no vigila (" + l[2:] + ")", ""
		}
	}
	out, code = sistema.Git(w.Dir, "log", "-1", "--format=%h", "HEAD", "--not", "--remotes")
	if code != 0 {
		return sinGit, ""
	}
	if out != "" {
		return "Tiene commits sin subir", ""
	}
	return "", duda
}

// regenerable dice si p, ignorado por git, es algo que se vuelve a generar.
func regenerable(p string) bool {
	switch name := filepath.Base(p); name {
	case "__pycache__", ".pytest_cache", ".DS_Store", "Thumbs.db", "tsconfig.tsbuildinfo":
		return true
	default:
		sib := limpieza.Nombres{}
		es, _ := os.ReadDir(filepath.Dir(p))
		for _, e := range es {
			sib[e.Name()] = true
		}
		_, _, ok := reconocer(name, sib)
		return ok && sistema.IsRealDir(p)
	}
}
