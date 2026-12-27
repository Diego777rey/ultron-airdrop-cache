package limpieza

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

// Scanner busca en los discos lo que reconocen las reglas.
type Scanner struct {
	Entorno
	Reglas   Reglas
	Roots    []string
	IdleDays int
	Now      time.Time
	Progress func(string)

	items    []*Item
	activity map[string]time.Time
}

// Carpetas del sistema donde no hay proyectos del usuario.
var skipNames = map[string]bool{
	"appdata": true, "$recycle.bin": true, "system volume information": true,
	"windows": true, "windows.old": true, "program files": true,
	"program files (x86)": true, "programdata": true, "recovery": true,
	"lost+found": true,
}

func skipDir(name string) bool {
	return strings.HasPrefix(name, ".") || (runtime.GOOS == "windows" && skipNames[strings.ToLower(name)]) || name == "lost+found"
}

// walk recorre dir y devuelve la fecha del archivo más nuevo, sin contar lo
// regenerable: así se sabe cuándo se trabajó por última vez en el proyecto.
func (s *Scanner) walk(dir, gitRoot string, dev uint64) time.Time {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return time.Time{}
	}
	s.Progress(dir)
	c := Carpeta{Dir: dir, Nombres: Nombres{}, GitRoot: gitRoot}
	for _, e := range entries {
		c.Nombres[e.Name()] = true
	}
	var last time.Time
	if c.Nombres[".git"] {
		c.GitRoot = dir
		for _, f := range []string{"HEAD", "index", "logs/HEAD"} {
			if fi, err := os.Stat(filepath.Join(sistema.GitAdminDir(dir), f)); err == nil {
				last = sistema.Newest(last, fi.ModTime())
			}
		}
	}
	// Programa de Electron instalado: lo que trae adentro no es un proyecto.
	if c.GitRoot == "" && filepath.Base(dir) == "resources" &&
		(c.Nombres["app.asar"] || sistema.Exists(filepath.Join(dir, "app", "package.json"))) {
		return time.Time{}
	}
	found := Nombres{} // lo que ya reconoció una regla no se recorre
	for _, r := range s.Reglas.PorCarpeta {
		for _, it := range r(c) {
			if rel, err := filepath.Rel(dir, it.Path); err == nil && !it.Visitar {
				found[strings.Split(rel, string(filepath.Separator))[0]] = true
			}
			s.add(it, dir)
		}
	}
	for _, e := range entries {
		name, p := e.Name(), filepath.Join(dir, e.Name())
		if !e.IsDir() {
			if fi, err := e.Info(); err == nil && fi.Mode().IsRegular() {
				last = sistema.Newest(last, fi.ModTime())
			}
			continue
		}
		if reResto.MatchString(name) {
			s.addLeftover(p)
			continue
		}
		if name == "node_modules" || found[name] || skipDir(name) {
			continue
		}
		if fi, err := e.Info(); err != nil || (dev != 0 && sistema.DeviceOf(fi) != dev) {
			continue
		}
		last = sistema.Newest(last, s.walk(p, c.GitRoot, dev))
	}
	s.activity[dir] = last
	return last
}

// add guarda lo que encontró una regla, si existe, y también los restos de una
// limpieza interrumpida en la misma carpeta.
func (s *Scanner) add(it *Item, walking string) {
	if it.Run != nil {
		s.items = append(s.items, it)
		return
	}
	if parent := filepath.Dir(it.Path); !it.Contents && parent != walking {
		es, _ := os.ReadDir(parent)
		for _, e := range es {
			if e.IsDir() && reResto.MatchString(e.Name()) {
				s.addLeftover(filepath.Join(parent, e.Name()))
			}
		}
	}
	if sistema.IsRealDir(it.Path) {
		s.items = append(s.items, it)
	}
}

func (s *Scanner) addLeftover(p string) {
	s.items = append(s.items, &Item{Cat: CatProyecto, Name: "Resto de una limpieza interrumpida", Path: p, Root: p, Selected: true, IdleDays: -1})
}

func (s *Scanner) Scan() []*Item {
	s.activity = map[string]time.Time{}
	if s.Now.IsZero() {
		s.Now = time.Now()
	}
	if s.Progress == nil {
		s.Progress = func(string) {}
	}
	for _, r := range s.Reglas.Fijas {
		for _, it := range r(s.Entorno) {
			s.add(it, "")
		}
	}
	for _, r := range dedupe(s.Roots) {
		if fi, err := os.Stat(r); err == nil {
			s.walk(r, sistema.GitRootOf(r), sistema.DeviceOf(fi))
		}
	}
	// Los worktrees de los agentes suelen estar en carpetas ocultas.
	for i := 0; i < len(s.items); i++ {
		p := s.items[i].Path
		if _, done := s.activity[p]; s.items[i].Visitar && !done {
			if fi, err := os.Stat(p); err == nil {
				s.walk(p, p, sistema.DeviceOf(fi))
			}
		}
	}
	s.Progress("Midiendo tamaños…")
	u := sistema.Snapshot()
	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	for _, it := range s.items {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			s.measureItem(it, u)
			if it.Size < MinSize {
				return
			}
			block(it, u)
			gitCheck(it)
			docCheck(it)
			if it.IdleDays == 0 {
				it.IdleDays = -1
				if t := s.activity[it.Root]; !t.IsZero() {
					it.IdleDays = max(0, int(s.Now.Sub(t).Hours()/24))
				}
				if it.NeedsIdle && it.IdleDays < s.IdleDays || it.MinIdle > 0 && it.IdleDays < it.MinIdle {
					it.Selected = false
				}
			}
			if it.Blocked != "" {
				it.Selected = false
			}
		}()
	}
	wg.Wait()
	var out []*Item
	seen := map[string]bool{}
	for _, it := range s.items {
		if s.dentroDeOtro(it) {
			continue
		}
		if it.Size >= MinSize && !seen[it.Cat+it.Path] {
			seen[it.Cat+it.Path] = true
			out = append(out, it)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Size > out[j].Size })
	for i, it := range out {
		it.ID = i + 1
	}
	return out
}

// dedupe resuelve enlaces y saca las raíces contenidas en otra del mismo disco.
func dedupe(roots []string) []string {
	var rs []string
	for _, r := range roots {
		if x, err := filepath.EvalSymlinks(r); err == nil {
			rs = append(rs, x)
		}
	}
	sort.Strings(rs)
	var out []string
	for _, r := range rs {
		dup := false
		for _, o := range out {
			if sistema.Under(r, o) && (r == o || sameDevice(r, o)) {
				dup = true
			}
		}
		if !dup {
			out = append(out, r)
		}
	}
	return out
}

func sameDevice(a, b string) bool {
	x, e1 := os.Stat(a)
	y, e2 := os.Stat(b)
	return e1 == nil && e2 == nil && sistema.DeviceOf(x) == sistema.DeviceOf(y)
}

// dentroDeOtro: si ya se va a borrar el worktree entero, no se listan aparte
// sus dependencias. Se contarían dos veces.
func (s *Scanner) dentroDeOtro(it *Item) bool {
	for _, o := range s.items {
		if o.Visitar && o.Selected && o != it && sistema.Under(it.Path, o.Path) {
			return true
		}
	}
	return false
}
