package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func put(t *testing.T, p string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, bytes.Repeat([]byte("x"), n), 0o644); err != nil {
		t.Fatal(err)
	}
}

const mb2 = 2 << 20

func gitInit(t *testing.T, dir string) {
	t.Helper()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Skip("sin git: ", string(out))
	}
}

func env(t *testing.T) string {
	h, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"GRADLE_USER_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME"} {
		t.Setenv(v, "")
	}
	t.Setenv("LOCALAPPDATA", filepath.Join(h, "AppData", "Local"))
	return h
}

func scanAt(h string, days int, now time.Time) map[string]*Item {
	s := &Scanner{home: h, tmp: filepath.Join(h, "tmp"), roots: []string{h}, idleDays: days, now: now}
	m := map[string]*Item{}
	for _, it := range s.Scan() {
		if r, err := filepath.Rel(h, it.Path); err == nil {
			m[filepath.ToSlash(r)] = it
		}
	}
	return m
}

func TestReconoceProyectosYNoLoAjeno(t *testing.T) {
	h := env(t)
	put(t, h+"/raro/ruta/web/package.json", 2)
	put(t, h+"/raro/ruta/web/angular.json", 2)
	put(t, h+"/raro/ruta/web/.gitignore", 0)
	os.WriteFile(h+"/raro/ruta/web/.gitignore", []byte("node_modules\n.angular\n"), 0o644)
	put(t, h+"/raro/ruta/web/node_modules/a/b.js", mb2)
	put(t, h+"/raro/ruta/web/.angular/cache/x", mb2)
	gitInit(t, h+"/raro/ruta/web")
	put(t, h+"/fotos/build/f.jpg", mb2)
	put(t, h+"/fotos/target/f.jpg", mb2)
	put(t, h+"/.editor/ext/package.json", 2)
	put(t, h+"/.editor/ext/node_modules/x", mb2)
	put(t, h+"/ide/resources/app/package.json", 2)
	put(t, h+"/ide/resources/app/node_modules/x", mb2)
	put(t, h+"/programa/package.json", 2)
	put(t, h+"/programa/node_modules/x", mb2)

	m := scanAt(h, 30, time.Now())
	if it := m["raro/ruta/web/.angular/cache"]; it == nil || !it.Selected {
		t.Fatalf("caché de Angular: %+v", it)
	}
	if it := m["raro/ruta/web/node_modules"]; it == nil || it.Selected {
		t.Fatalf("node_modules reciente no debe preseleccionarse: %+v", it)
	}
	for _, p := range []string{"fotos/build", "fotos/target", ".editor/ext/node_modules", "ide/resources/app/node_modules"} {
		if m[p] != nil {
			t.Errorf("no debía listar %s", p)
		}
	}
	m = scanAt(h, 30, time.Now().AddDate(0, 0, 60))
	if it := m["raro/ruta/web/node_modules"]; it == nil || !it.Selected {
		t.Fatalf("node_modules viejo debe preseleccionarse: %+v", it)
	}
	if it := m["programa/node_modules"]; it == nil || it.Selected {
		t.Fatalf("sin lockfile ni git no se preselecciona: %+v", it)
	}
}

func TestNoBorraLoVersionado(t *testing.T) {
	h := env(t)
	p := h + "/lib"
	gitInit(t, p)
	put(t, p+"/package.json", 2)
	put(t, p+"/dist/a.js", mb2)
	if out, err := exec.Command("git", "-C", p, "add", ".").CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
	it := scanAt(h, 0, time.Now())["lib/dist"]
	if it == nil || it.Blocked == "" {
		t.Fatalf("dist versionado debe quedar bloqueado: %+v", it)
	}
	it.Blocked = "" // aunque el análisis fuera viejo, clean vuelve a mirar
	if r := clean(it); r.Error == "" || !exists(p+"/dist/a.js") {
		t.Fatalf("lo borró: %+v", r)
	}
}

func TestServidoresJava(t *testing.T) {
	h := env(t)
	put(t, h+"/x/tc/conf/server.xml", 2)
	put(t, h+"/x/tc/webapps/app.war", mb2)
	put(t, h+"/x/tc/work/Catalina/j.class", mb2)
	put(t, h+"/x/wf/jboss-modules.jar", 2)
	put(t, h+"/x/wf/standalone/tmp/v", mb2)
	put(t, h+"/x/wf/standalone/data/db", mb2)
	put(t, h+"/x/d1/config/domain.xml", 2)
	put(t, h+"/x/d1/generated/v", mb2)
	m := scanAt(h, 30, time.Now())
	for _, p := range []string{"x/tc/work", "x/wf/standalone/tmp", "x/d1/generated"} {
		it := m[p]
		if it == nil {
			t.Fatalf("falta %s", p)
		}
		if it.Blocked != "" {
			t.Skip("procesos no disponibles: ", it.Blocked)
		}
		if r := clean(it); r.Error != "" || r.Freed < mb2 {
			t.Fatalf("%s: %+v", p, r)
		}
		if es, err := os.ReadDir(filepath.Join(h, p)); err != nil || len(es) != 0 {
			t.Fatalf("%s debe quedar vacía pero existir", p)
		}
	}
	if !exists(h+"/x/tc/webapps/app.war") || !exists(h+"/x/wf/standalone/data/db") {
		t.Fatal("borró datos del servidor")
	}
}

func TestTemporalesDeSpring(t *testing.T) {
	h := env(t)
	put(t, h+"/tmp/tomcat.8081.123/work/x", mb2)
	put(t, h+"/tmp/otra/x", mb2)
	if m := scanAt(h, 30, time.Now()); m["tmp"] != nil && strings.Contains(m["tmp"].Name, "Spring") {
		t.Fatal("un temporal de hoy no se toca")
	}
	s := &Scanner{home: h, tmp: h + "/tmp", now: time.Now().AddDate(0, 0, 3)}
	for _, it := range s.Scan() {
		if it.Cat == catJava && (len(it.children) != 1 || filepath.Base(it.children[0].path) != "tomcat.8081.123") {
			t.Fatalf("eligió mal: %+v", it.children)
		}
	}
}

func TestLimpiaSinSeguirEnlaces(t *testing.T) {
	h := env(t)
	put(t, h+"/importante/doc", 10)
	put(t, h+"/p/angular.json", 2)
	put(t, h+"/p/.angular/cache/x", mb2)
	if os.Symlink(h+"/importante", h+"/p/.angular/cache/link") != nil {
		t.Skip("sin enlaces")
	}
	it := scanAt(h, 30, time.Now())["p/.angular/cache"]
	if it == nil {
		t.Fatal("no lo encontró")
	}
	if r := clean(it); r.Error != "" || r.Freed < mb2 {
		t.Fatalf("%+v", r)
	}
	if !exists(h + "/importante/doc") {
		t.Fatal("siguió el enlace y borró lo de afuera")
	}
	if exists(it.Path) {
		t.Fatal("no borró la caché")
	}
	if es, _ := os.ReadDir(h + "/p/.angular"); len(es) != 0 {
		t.Fatal("quedaron restos")
	}
}

func TestRetomaLimpiezaInterrumpida(t *testing.T) {
	h := env(t)
	put(t, h+"/p/angular.json", 2)
	put(t, h+"/p/.angular/cache.ultron-borrando-123/x", mb2)
	it := scanAt(h, 30, time.Now())["p/.angular/cache.ultron-borrando-123"]
	if it == nil {
		t.Fatal("no encontró el resto")
	}
	if r := clean(it); r.Error != "" || exists(it.Path) {
		t.Fatalf("%+v", r)
	}
}

func TestEnUso(t *testing.T) {
	r := t.TempDir()
	p := filepath.Join(r, "proyecto")
	u := &usage{}
	u.add(proc{name: "node", cwd: p + "-otro", cmd: "node " + p + "-otro" + string(filepath.Separator) + "x"})
	if w := u.inUse(filepath.Join(p, "node_modules"), p); w != "" {
		t.Fatal("confundió un nombre parecido: ", w)
	}
	u.add(proc{name: "java", cmd: "java -cp " + filepath.Join(p, "target", "classes")})
	if u.inUse(filepath.Join(p, "target"), p) == "" {
		t.Fatal("no detectó el backend corriendo")
	}
}

// La garantía principal: limpiar todo lo recomendado no toca nada propio.
func TestNuncaBorraProyectosNiDocumentos(t *testing.T) {
	h := env(t)
	p := h + "/Documentos/web"
	gitInit(t, p)
	propios := []string{
		p + "/package.json", p + "/angular.json", p + "/pom.xml", p + "/src/main.ts", p + "/.env",
		h + "/Documentos/tesis.docx", h + "/Documentos/build/plano.pdf", h + "/Descargas/factura.pdf",
		p + "/target/informe.xlsx",
	}
	for _, f := range propios {
		put(t, f, mb2)
	}
	put(t, p+"/.gitignore", 0)
	os.WriteFile(p+"/.gitignore", []byte("node_modules\n.angular\ndist\ntarget\n.env\n"), 0o644)
	regenerables := []string{p + "/node_modules/a/i.js", p + "/dist/main.js", p + "/.angular/cache/x"}
	for _, f := range regenerables {
		put(t, f, mb2)
	}
	for _, it := range scanAt(h, 30, time.Now().AddDate(1, 0, 0)) {
		if it.Selected {
			if r := clean(it); r.Error != "" {
				t.Errorf("%+v", r)
			}
		}
	}
	for _, f := range propios {
		if !exists(f) {
			t.Errorf("BORRÓ %s", f)
		}
	}
	for _, f := range regenerables {
		if exists(f) {
			t.Errorf("no borró %s", f)
		}
	}
}

func TestNavegadorAbierto(t *testing.T) {
	d := t.TempDir()
	u := &usage{}
	u.add(proc{name: "Chrome.exe"})
	a, b := &Item{Path: d, root: d, proc: "chrome", Selected: true}, &Item{Path: d, root: d, proc: "firefox", Selected: true}
	block(a, u)
	block(b, u)
	if a.Blocked == "" || a.Selected || b.Blocked != "" {
		t.Fatalf("%+v %+v", a, b)
	}
}

func TestNavegadoresSinMarcarYVentanaPropia(t *testing.T) {
	h := env(t)
	for _, p := range []string{"/.cache/google-chrome/x", "/AppData/Local/Google/Chrome/User Data/Default/Cache/x"} {
		put(t, h+p, mb2)
	}
	n := 0
	for _, it := range scanAt(h, 0, time.Now()) {
		if it.proc != "" {
			n++
			if it.Selected || !it.Manual {
				t.Errorf("no debe venir marcada: %+v", it)
			}
		}
	}
	if n != 1 {
		t.Fatalf("esperaba una caché de navegador, hay %d", n)
	}
	u := &usage{}
	u.add(proc{name: "chrome", cmd: "chrome --app=x --user-data-dir=/c/" + marcaPerfil + "1"})
	if u.names["chrome"] {
		t.Fatal("nuestra ventana cuenta como navegador abierto")
	}
}

// Un archivo abierto en la carpeta temporal no bloquea el resto.
func TestTemporalEnUsoParcial(t *testing.T) {
	h := env(t)
	put(t, h+"/tmp/usada/x", mb2)
	put(t, h+"/tmp/vieja/x", mb2)
	u := &usage{open: []string{filepath.Join(h, "tmp", "usada", "x")}}
	it := &Item{Path: filepath.Join(h, "tmp"), root: filepath.Join(h, "tmp"), contents: true, olderThan: time.Hour}
	(&Scanner{now: time.Now().AddDate(0, 0, 1)}).measureItem(it, u)
	block(it, u)
	if it.Blocked != "" || len(it.children) != 1 || filepath.Base(it.children[0].path) != "vieja" {
		t.Fatalf("%q %+v", it.Blocked, it.children)
	}
}

func TestAPIExigeToken(t *testing.T) {
	a := &app{token: "bueno", host: "127.0.0.1:1"}
	for _, c := range []struct {
		host, tok string
		want      int
	}{{"127.0.0.1:1", "malo", 403}, {"127.0.0.1:1", "", 403}, {"evil.com", "bueno", 403}, {"127.0.0.1:1", "bueno", 202}} {
		r := httptest.NewRequest("POST", "/api/clean", strings.NewReader(`{"ids":[]}`))
		r.Host = c.host
		r.Header.Set("X-Token", c.tok)
		w := httptest.NewRecorder()
		a.routes().ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%+v: %d", c, w.Code)
		}
	}
	_ = http.StatusOK
}
