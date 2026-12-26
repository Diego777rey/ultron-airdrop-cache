package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	catProyecto = "Cachés de proyectos"
	catBuild    = "Dependencias y compilaciones"
	catJava     = "Servidores Java"
	catUsuario  = "Cachés de herramientas"
	catSistema  = "Sistema operativo"
)

// Lo que pesa menos que esto no se muestra.
const minSize = 1 << 20

const sufijoBorrado = ".ultron-borrando-"

var reResto = regexp.MustCompile(`\.ultron-borrando-\d+$`)

type child struct {
	path string
	size int64
}

// Item es algo que se puede limpiar. O se borra Path entera, o solo los
// children (cuando la carpeta tiene que seguir existiendo), o se ejecuta run.
type Item struct {
	ID       int    `json:"id"`
	Cat      string `json:"cat"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	IdleDays int    `json:"idleDays"` // -1: no aplica
	Selected bool   `json:"selected"`
	Blocked  string `json:"blocked"` // motivo por el que no se puede borrar
	Note     string `json:"note"`
	Manual   bool   `json:"manual"` // dudoso: hay que marcarlo uno por uno

	root       string // proyecto o servidor dueño, para saber si está en uso
	contents   bool
	olderThan  time.Duration
	filter     func(string) bool
	java       bool // se bloquea si hay algún Java corriendo
	needsIdle  bool // solo se preselecciona si el proyecto está quieto
	gitDir     string
	admin      bool   // pide contraseña
	proc       string // programa que tiene que estar cerrado
	trashInfo  string // papelera de Linux: datos de cada archivo tirado
	parentName [2]string
	children   []child
	check      func() error
	run        func() error
}

type Scanner struct {
	home, tmp string
	roots     []string
	idleDays  int
	now       time.Time
	progress  func(string)

	items    []*Item
	activity map[string]time.Time
}

func exists(p string) bool { _, err := os.Lstat(p); return err == nil }

func isRealDir(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.IsDir()
}

// under dice si p es dir o está dentro de dir.
func under(p, dir string) bool {
	if runtime.GOOS == "windows" {
		p, dir = strings.ToLower(p), strings.ToLower(dir)
	}
	if p == dir {
		return true
	}
	return strings.HasPrefix(p, strings.TrimSuffix(dir, string(filepath.Separator))+string(filepath.Separator))
}

type nameSet map[string]bool

func (n nameSet) any(names ...string) bool {
	for _, x := range names {
		if n[x] {
			return true
		}
	}
	return false
}

// projectRule reconoce una carpeta regenerable por su nombre Y por los
// archivos que tiene al lado. El nombre solo nunca alcanza.
func projectRule(name string, sib nameSet) (label string, needsIdle, ok bool) {
	js := sib["package.json"]
	gradle := sib.any("build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts")
	switch name {
	case "node_modules":
		return "Dependencias de Node", true, js
	case "target":
		if sib["pom.xml"] {
			return "Compilación de Maven", true, true
		}
		return "Compilación de Rust", true, sib["Cargo.toml"]
	case "build":
		return "Compilación de Gradle", true, gradle
	case ".gradle":
		return "Caché de Gradle del proyecto", false, gradle
	case "dist":
		return "Compilación web", true, js
	case ".next", ".nuxt":
		return "Compilación de " + strings.Title(name[1:]), true, js
	case ".turbo", ".parcel-cache":
		return "Caché de " + name[1:], false, js
	}
	return "", false, false
}

// Carpetas del sistema donde no hay proyectos del usuario.
var skipNames = map[string]bool{
	"appdata": true, "$recycle.bin": true, "system volume information": true,
	"windows": true, "windows.old": true, "program files": true,
	"program files (x86)": true, "programdata": true, "recovery": true,
	"lost+found": true,
}

func (s *Scanner) skipDir(name string) bool {
	return strings.HasPrefix(name, ".") || (runtime.GOOS == "windows" && skipNames[strings.ToLower(name)]) || name == "lost+found"
}

func newest(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func gitRootOf(dir string) string {
	for {
		if exists(filepath.Join(dir, ".git")) {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			return ""
		}
		dir = up
	}
}

// walk recorre dir y devuelve la fecha del archivo más nuevo, sin contar lo
// regenerable: así se sabe cuándo se trabajó por última vez en el proyecto.
func (s *Scanner) walk(dir, gitRoot string, dev uint64) time.Time {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return time.Time{}
	}
	s.progress(dir)
	sib := nameSet{}
	for _, e := range entries {
		sib[e.Name()] = true
	}
	if sib[".git"] {
		gitRoot = dir
	}
	root := dir
	if gitRoot != "" {
		root = gitRoot
	}
	// Programa de Electron instalado: lo que trae adentro no es un proyecto.
	if gitRoot == "" && filepath.Base(dir) == "resources" &&
		(sib["app.asar"] || exists(filepath.Join(dir, "app", "package.json"))) {
		return time.Time{}
	}
	server := s.javaServer(dir, sib)
	var last time.Time
	for _, e := range entries {
		name, p := e.Name(), filepath.Join(dir, e.Name())
		if !e.IsDir() {
			if fi, err := e.Info(); err == nil && fi.Mode().IsRegular() {
				last = newest(last, fi.ModTime())
			}
			continue
		}
		if reResto.MatchString(name) {
			s.addLeftover(p)
			continue
		}
		if name == ".git" {
			for _, f := range []string{"HEAD", "index", "logs/HEAD"} {
				if fi, err := os.Stat(filepath.Join(p, f)); err == nil {
					last = newest(last, fi.ModTime())
				}
			}
			continue
		}
		if name == ".angular" && sib["angular.json"] {
			s.leftovers(p)
			s.addProject(filepath.Join(p, "cache"), "Caché de Angular", dir, root, gitRoot, "angular.json", false)
			continue
		}
		if label, idle, ok := projectRule(name, sib); ok {
			s.addProject(p, label, dir, root, gitRoot, "", idle)
			continue
		}
		if name == "node_modules" || server[name] || s.skipDir(name) {
			continue
		}
		if fi, err := e.Info(); err != nil || (dev != 0 && deviceOf(fi) != dev) {
			continue
		}
		last = newest(last, s.walk(p, gitRoot, dev))
	}
	s.activity[dir] = last
	return last
}

func (s *Scanner) addProject(path, label, project, root, gitRoot, marker string, idle bool) {
	if !isRealDir(path) {
		return
	}
	it := &Item{Cat: catProyecto, Name: label + " · " + filepath.Base(project), Path: path,
		root: root, needsIdle: idle, Selected: true, gitDir: gitRoot}
	if idle {
		it.Cat = catBuild
	}
	base := filepath.Base(path)
	it.check = func() error {
		if marker != "" {
			if !exists(filepath.Join(project, marker)) {
				return fmt.Errorf("el proyecto cambió desde el análisis")
			}
			return nil
		}
		sib := nameSet{}
		es, _ := os.ReadDir(project)
		for _, e := range es {
			sib[e.Name()] = true
		}
		if _, _, ok := projectRule(base, sib); !ok {
			return fmt.Errorf("el proyecto cambió desde el análisis")
		}
		return nil
	}
	// Un programa instalado también puede traer package.json y node_modules.
	if base == "node_modules" && gitRoot == "" {
		lock := false
		for _, l := range []string{"package-lock.json", "yarn.lock", "pnpm-lock.yaml", "bun.lock", "bun.lockb"} {
			lock = lock || exists(filepath.Join(project, l))
		}
		if !lock {
			it.Selected, it.Manual, it.Note = false, true, "Puede ser parte de un programa instalado: revisalo antes de borrar"
		}
	} else if gitRoot == "" && idle {
		it.Selected, it.Manual, it.Note = false, true, "El proyecto no usa git: confirmá que sea regenerable"
	}
	s.items = append(s.items, it)
}

func (s *Scanner) addLeftover(p string) {
	s.items = append(s.items, &Item{Cat: catProyecto, Name: "Resto de una limpieza interrumpida", Path: p, root: p, Selected: true, IdleDays: -1})
}

func (s *Scanner) leftovers(dir string) {
	es, _ := os.ReadDir(dir)
	for _, e := range es {
		if e.IsDir() && reResto.MatchString(e.Name()) {
			s.addLeftover(filepath.Join(dir, e.Name()))
		}
	}
}

// javaServer reconoce un servidor instalado en dir y agrega sus temporales.
// Se vacían las carpetas pero no se eliminan: Tomcat no arranca sin temp/.
func (s *Scanner) javaServer(dir string, sib nameSet) nameSet {
	found := nameSet{}
	add := func(kind, rel string) {
		found[strings.Split(rel, "/")[0]] = true
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if isRealDir(p) {
			s.items = append(s.items, &Item{Cat: catJava, Name: kind + " (" + rel + ") · " + filepath.Base(dir),
				Path: p, root: dir, contents: true, java: true, Selected: true, IdleDays: -1})
		}
	}
	has := func(rel string) bool { return exists(filepath.Join(dir, filepath.FromSlash(rel))) }
	switch {
	case sib["conf"] && sib["webapps"] && has("conf/server.xml"):
		add("Tomcat", "work")
		add("Tomcat", "temp")
	case sib["jboss-modules.jar"]:
		// No se marca standalone/ como visitada entera: solo su tmp.
		add("WildFly", "standalone/tmp")
		add("WildFly", "domain/tmp")
	case sib["config"] && has("config/domain.xml"):
		add("Payara/GlassFish", "generated")
		add("Payara/GlassFish", "osgi-cache")
	case sib["start.jar"] && sib["work"] && (sib["webapps"] || sib["start.d"]):
		add("Jetty", "work")
	}
	return found
}

var reJavaTmp = regexp.MustCompile(`^(tomcat\.\d+\.|tomcat\.\d+$|tomcat-docbase\.|jetty-\d|jetty-docbase\.|undertow\.\d+\.|undertow-docbase\.)`)

// fixed agrega las cachés de herramientas que están siempre en el mismo lugar.
func (s *Scanner) fixed() {
	add := func(cat, name, path string, sel bool, note string) *Item {
		if !isRealDir(path) {
			return &Item{}
		}
		it := &Item{Cat: cat, Name: name, Path: path, root: path, Selected: sel, Manual: !sel, Note: note, IdleDays: -1}
		s.items = append(s.items, it)
		return it
	}
	h := func(p ...string) string { return filepath.Join(append([]string{s.home}, p...)...) }
	const red = "Se vuelve a descargar cuando haga falta"

	gradle := os.Getenv("GRADLE_USER_HOME")
	if gradle == "" {
		gradle = h(".gradle")
	}
	add(catUsuario, "Gradle", filepath.Join(gradle, "caches"), true, red)
	s.leftovers(gradle)
	add(catUsuario, "Maven (repositorio local)", h(".m2", "repository"), false,
		"Puede tener librerías propias instaladas con mvn install que no se vuelven a bajar")
	s.leftovers(h(".m2"))
	for _, c := range userCaches(s.home) {
		add(catUsuario, c.name, c.path, c.sel, c.note)
		s.leftovers(filepath.Dir(c.path))
	}
	for _, b := range browserCaches(s.home) {
		add(catSistema, "Caché de "+b.name, b.path, false, "Los sitios pueden tardar más en cargar la primera vez. No borra contraseñas ni sesiones").proc = b.note
		s.leftovers(filepath.Dir(b.path))
	}
	if it := add(catJava, "Temporales de Spring Boot y servidores embebidos", s.tmp, true, ""); it.Path != "" {
		it.contents, it.java, it.olderThan = true, true, 24*time.Hour
		it.filter = reJavaTmp.MatchString
	}
	s.items = append(s.items, s.systemItems()...)
}

// measure suma lo que ocupa p en disco, contando una vez los enlaces duros.
func measure(p string) (size int64, last time.Time) {
	seen := map[[2]uint64]bool{}
	filepath.WalkDir(p, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		n, key, links := diskUse(fi)
		if links > 1 && !fi.IsDir() {
			if seen[key] {
				return nil
			}
			seen[key] = true
		}
		size += n
		last = newest(last, fi.ModTime())
		return nil
	})
	return
}

func (s *Scanner) measureItem(it *Item, u *usage) {
	if it.run != nil {
		return // ya viene medido
	}
	if !it.contents {
		it.Size, _ = measure(it.Path)
		return
	}
	es, _ := os.ReadDir(it.Path)
	for _, e := range es {
		if it.filter != nil && !it.filter(e.Name()) {
			continue
		}
		p := filepath.Join(it.Path, e.Name())
		if it.olderThan > 0 && u.inUse(p, p) != "" {
			continue
		}
		n, last := measure(p)
		if it.olderThan > 0 && s.now.Sub(last) < it.olderThan {
			continue
		}
		it.children = append(it.children, child{p, n})
		it.Size += n
	}
}

var reDocumento = regexp.MustCompile(`(?i)\.(docx?|xlsx?|pptx?|od[tsp]|pdf|csv|psd|ai|kdbx|bak|dump|sqlite3?|db|pem|p12|pfx|jks|keystore)$`)

// docCheck no preselecciona una compilación que tenga documentos adentro:
// alguien pudo haber guardado ahí algo que no se regenera.
func docCheck(it *Item) {
	if it.Cat != catBuild || filepath.Base(it.Path) == "node_modules" {
		return
	}
	filepath.WalkDir(it.Path, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && reDocumento.MatchString(d.Name()) {
			it.Selected, it.Manual, it.Note = false, true, "Tiene documentos o datos adentro ("+d.Name()+"): revisala antes de borrar"
			return filepath.SkipAll
		}
		return nil
	})
}

func git(dir string, args ...string) (string, int) {
	c := exec.Command("git", append([]string{"-c", "core.fsmonitor=false", "-C", dir}, args...)...)
	hideWindow(c)
	out, err := c.Output()
	if err == nil {
		return string(out), 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return string(out), ee.ExitCode()
	}
	return "", -1
}

// gitCheck evita borrar carpetas versionadas (hay repos que guardan dist/).
func gitCheck(it *Item) {
	if it.gitDir == "" || it.Blocked != "" {
		return
	}
	dir, name := filepath.Dir(it.Path), filepath.Base(it.Path)
	out, code := git(dir, "ls-files", "-z", "--", name)
	switch {
	case code != 0:
		it.Selected, it.Manual, it.Note = false, true, "No se pudo consultar git: revisalo antes de borrar"
	case out != "":
		it.Blocked = "Tiene archivos guardados en git"
	default:
		if _, code := git(dir, "check-ignore", "-q", "--", name); code != 0 {
			it.Selected, it.Manual, it.Note = false, true, "Git no la ignora: revisala antes de borrar"
		}
	}
}

func block(it *Item, u *usage) {
	if it.run != nil || it.Blocked != "" {
		return
	}
	// La carpeta temporal siempre está en uso: ahí se mira hijo por hijo.
	if why := u.inUse(it.Path, it.root); why != "" && it.olderThan == 0 {
		it.Blocked = why
	} else if it.proc != "" && u.names[it.proc] {
		it.Blocked = "Cerrá el navegador y volvé a analizar"
	} else if it.java && u.unknown {
		it.Blocked = "No se pudo comprobar si el servidor está corriendo"
	} else if it.java && it.filter != nil && u.javaRunning {
		it.Blocked = "Hay un programa Java corriendo"
	} else if !writable(filepath.Dir(it.Path)) || !writable(it.Path) {
		it.Blocked = "Hace falta permiso de administrador"
	}
	if it.Blocked != "" {
		it.Selected = false
	}
}

func (s *Scanner) Scan() []*Item {
	s.activity = map[string]time.Time{}
	if s.now.IsZero() {
		s.now = time.Now()
	}
	if s.progress == nil {
		s.progress = func(string) {}
	}
	s.fixed()
	for _, r := range dedupe(s.roots) {
		if fi, err := os.Stat(r); err == nil {
			s.walk(r, gitRootOf(r), deviceOf(fi))
		}
	}
	s.progress("Midiendo tamaños…")
	u := snapshot()
	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	for _, it := range s.items {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			s.measureItem(it, u)
			if it.Size < minSize {
				return
			}
			block(it, u)
			gitCheck(it)
			docCheck(it)
			if it.IdleDays == 0 {
				it.IdleDays = -1
				if t := s.activity[it.root]; !t.IsZero() {
					it.IdleDays = max(0, int(s.now.Sub(t).Hours()/24))
				}
				if it.needsIdle && it.IdleDays < s.idleDays {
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
		if it.Size >= minSize && !seen[it.Cat+it.Path] {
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
			if under(r, o) && (r == o || sameDevice(r, o)) {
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
	return e1 == nil && e2 == nil && deviceOf(x) == deviceOf(y)
}
