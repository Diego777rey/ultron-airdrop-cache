package limpieza

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

type Result struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Freed int64  `json:"freed"`
	Error string `json:"error"`
}

// Clean vuelve a comprobar todo antes de borrar: entre el análisis y el click
// el usuario pudo haber levantado un servidor.
func Clean(it *Item) Result {
	r := Result{ID: it.ID, Name: it.Name}
	fail := func(err error) Result { r.Error = err.Error(); return r }
	if it.Blocked != "" {
		return fail(fmt.Errorf("%s", it.Blocked))
	}
	if it.Run != nil {
		if err := it.Run(); err != nil {
			return fail(err)
		}
		r.Freed = it.Size
		return r
	}
	if !sistema.IsRealDir(it.Path) {
		return r // ya no está: por ejemplo, se borró junto con su worktree
	}
	now := *it
	u := sistema.Snapshot()
	block(&now, u)
	gitCheck(&now)
	if now.Blocked != "" {
		return fail(fmt.Errorf("%s", now.Blocked))
	}
	if it.Check != nil {
		if err := it.Check(); err != nil {
			return fail(err)
		}
	}
	if it.Remove != nil {
		size, _ := Measure(it.Path) // pudo haberse limpiado una parte recién
		if err := it.Remove(); err != nil {
			return fail(err)
		}
		r.Freed = size
		return r
	}
	if it.Contents {
		var first error
		for _, c := range it.children {
			if it.OlderThan > 0 && u.InUse(c.path, c.path) != "" {
				continue
			}
			if err := sistema.RemoveTree(c.path); err != nil {
				if first == nil {
					first = err
				}
				continue
			}
			r.Freed += c.size
			if it.TrashInfo != "" {
				os.Remove(filepath.Join(it.TrashInfo, filepath.Base(c.path)+".trashinfo"))
			}
		}
		if first != nil {
			return fail(fmt.Errorf("quedaron archivos sin borrar: %w", first))
		}
		return r
	}
	// Renombrar primero hace que sea todo o nada: en Windows falla si algún
	// programa tiene un archivo abierto adentro, y entonces no se tocó nada.
	trash := it.Path
	if !reResto.MatchString(filepath.Base(it.Path)) {
		trash = fmt.Sprintf("%s%s%d", it.Path, sufijoBorrado, time.Now().UnixNano())
		if err := os.Rename(it.Path, trash); err != nil {
			return fail(fmt.Errorf("está en uso o sin permiso, no se borró nada: %w", err))
		}
	}
	if err := sistema.RemoveTree(trash); err != nil {
		left, _ := Measure(trash)
		r.Freed = max(0, it.Size-left)
		return fail(fmt.Errorf("quedaron restos en %s: %w", trash, err))
	}
	r.Freed = it.Size
	return r
}
