package reglas

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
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
	for _, v := range []string{"GRADLE_USER_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME", "XDG_CONFIG_HOME"} {
		t.Setenv(v, "")
	}
	t.Setenv("LOCALAPPDATA", filepath.Join(h, "AppData", "Local"))
	t.Setenv("APPDATA", filepath.Join(h, "AppData", "Roaming"))
	return h
}

func scanAt(h string, days int, now time.Time) map[string]*limpieza.Item {
	s := &limpieza.Scanner{Entorno: limpieza.Entorno{Home: h, Tmp: filepath.Join(h, "tmp")}, Reglas: Todas(), Roots: []string{h}, IdleDays: days, Now: now}
	m := map[string]*limpieza.Item{}
	for _, it := range s.Scan() {
		// Los tests borran lo que devuelve esto: nunca nada de afuera de h.
		if r, err := filepath.Rel(h, it.Path); err == nil && filepath.IsLocal(r) && it.Run == nil {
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

func TestLosTestsNoSalenDeSuCarpeta(t *testing.T) {
	h := env(t)
	for p, it := range scanAt(h, 0, time.Now()) {
		if !sistema.Under(it.Path, h) || it.Run != nil {
			t.Errorf("%s apunta al sistema real", p)
		}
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
	if r := limpieza.Clean(it); r.Error == "" || !sistema.Exists(p+"/dist/a.js") {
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
		if r := limpieza.Clean(it); r.Error != "" || r.Freed < mb2 {
			t.Fatalf("%s: %+v", p, r)
		}
		if es, err := os.ReadDir(filepath.Join(h, p)); err != nil || len(es) != 0 {
			t.Fatalf("%s debe quedar vacía pero existir", p)
		}
	}
	if !sistema.Exists(h+"/x/tc/webapps/app.war") || !sistema.Exists(h+"/x/wf/standalone/data/db") {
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
	s := &limpieza.Scanner{Entorno: limpieza.Entorno{Home: h, Tmp: h + "/tmp"}, Reglas: Todas(), Now: time.Now().AddDate(0, 0, 3)}
	for _, it := range s.Scan() {
		if it.Cat == limpieza.CatJava && (len(it.Children()) != 1 || filepath.Base(it.Children()[0]) != "tomcat.8081.123") {
			t.Fatalf("eligió mal: %+v", it.Children())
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
	if r := limpieza.Clean(it); r.Error != "" || r.Freed < mb2 {
		t.Fatalf("%+v", r)
	}
	if !sistema.Exists(h + "/importante/doc") {
		t.Fatal("siguió el enlace y borró lo de afuera")
	}
	if sistema.Exists(it.Path) {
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
	if r := limpieza.Clean(it); r.Error != "" || sistema.Exists(it.Path) {
		t.Fatalf("%+v", r)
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
	for _, f := range regenerables {
		if sistema.Exists(f) {
			t.Errorf("no borró %s", f)
		}
	}
}

func TestNavegadoresSinMarcar(t *testing.T) {
	h := env(t)
	for _, p := range []string{"/.cache/google-chrome/x", "/AppData/Local/Google/Chrome/User Data/Default/Cache/x"} {
		put(t, h+p, mb2)
	}
	n := 0
	for _, it := range scanAt(h, 0, time.Now()) {
		if it.Proc != "" {
			n++
			if it.Selected || !it.Manual {
				t.Errorf("no debe venir marcada: %+v", it)
			}
		}
	}
	if n != 1 {
		t.Fatalf("esperaba una caché de navegador, hay %d", n)
	}
}
