package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Result struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Freed int64  `json:"freed"`
	Error string `json:"error"`
}

// clean vuelve a comprobar todo antes de borrar: entre el análisis y el click
// el usuario pudo haber levantado un servidor.
func clean(it *Item) Result {
	r := Result{ID: it.ID, Name: it.Name}
	fail := func(err error) Result { r.Error = err.Error(); return r }
	if it.Blocked != "" {
		return fail(fmt.Errorf("%s", it.Blocked))
	}
	if it.run != nil {
		if err := it.run(); err != nil {
			return fail(err)
		}
		r.Freed = it.Size
		return r
	}
	if !isRealDir(it.Path) {
		return fail(fmt.Errorf("la carpeta ya no existe"))
	}
	now := *it
	u := snapshot()
	block(&now, u)
	gitCheck(&now)
	if now.Blocked != "" {
		return fail(fmt.Errorf("%s", now.Blocked))
	}
	if it.check != nil {
		if err := it.check(); err != nil {
			return fail(err)
		}
	}
	if it.contents {
		var first error
		for _, c := range it.children {
			if it.olderThan > 0 && u.inUse(c.path, c.path) != "" {
				continue
			}
			if err := removeTree(c.path); err != nil {
				if first == nil {
					first = err
				}
				continue
			}
			r.Freed += c.size
			if it.trashInfo != "" {
				os.Remove(filepath.Join(it.trashInfo, filepath.Base(c.path)+".trashinfo"))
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
	if err := removeTree(trash); err != nil {
		left, _ := measure(trash)
		r.Freed = max(0, it.Size-left)
		return fail(fmt.Errorf("quedaron restos en %s: %w", trash, err))
	}
	r.Freed = it.Size
	return r
}
