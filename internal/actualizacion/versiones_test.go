package actualizacion

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"v1.0.1", "v1.0.0", true}, {"v1.10.0", "v1.9.9", true}, {"v1.0.0", "v1.0.0", false}, {"v1.0.0", "v2.0.0", false},
		{"v1.0.0", "desarrollo", true}, {"basura", "v1.0.0", false}} {
		if newer(c.a, c.b) != c.want {
			t.Errorf("%+v", c)
		}
	}
}

const pkg = "github.com/Diego777rey/ultron-airdrop-cache/internal/actualizacion."

// Compila la aplicación como v1.0.0 y la hace actualizarse sola a la v1.2.0
// desde un GitHub de mentira, con y sin descarga dañada.
func TestActualizacionReal(t *testing.T) {
	dir := t.TempDir()
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	defer srv.Close()
	build := func(out, v string) {
		c := exec.Command("go", "build", "-ldflags", "-X "+pkg+"Version="+v+" -X "+pkg+"apiBase="+srv.URL+" -X "+pkg+"downloadBase="+srv.URL+"/", "-o", out, "../../cmd/ultron")
		if b, err := c.CombinedOutput(); err != nil {
			t.Fatal(string(b))
		}
	}
	exe, nueva := filepath.Join(dir, "app", "ultron.exe"), filepath.Join(dir, "nueva.exe")
	build(exe, "v1.0.0")
	build(nueva, "v1.2.0")
	b, err := os.ReadFile(nueva)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	digest := "sha256:" + hex.EncodeToString(sum[:])
	mux.HandleFunc("/bin", func(w http.ResponseWriter, _ *http.Request) { w.Write(b) })
	mux.HandleFunc("/repos/"+repo+"/releases", func(w http.ResponseWriter, _ *http.Request) {
		rel := func(tag string, draft bool) map[string]any {
			return map[string]any{"tag_name": tag, "draft": draft, "published_at": "2026-01-02T03:04:05Z", "body": "* fix: algo by @x in https://y",
				"assets": []any{map[string]any{"name": assetName(), "digest": digest, "size": len(b), "browser_download_url": srv.URL + "/bin"}}}
		}
		json.NewEncoder(w).Encode([]any{rel("v1.1.0", false), rel("v9.0.0", true), rel("v1.2.0", false)})
	})

	good := digest
	digest = "sha256:" + hex.EncodeToString(make([]byte, 32))
	if out, err := exec.Command(exe, "--actualizar").CombinedOutput(); err == nil {
		t.Fatalf("aceptó una descarga dañada: %s", out)
	}
	if v := versionOf(exe); v != "v1.0.0" {
		t.Fatalf("tocó el ejecutable: %q", v)
	}
	digest = good
	if out, err := exec.Command(exe, "--actualizar").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if v := versionOf(exe); v != "v1.2.0" {
		t.Fatalf("no se actualizó: %q", v)
	}
	if out, err := exec.Command(exe, "--actualizar").CombinedOutput(); err == nil {
		t.Fatalf("no debía haber nada más nuevo: %s", out)
	}
	es, _ := os.ReadDir(filepath.Dir(exe))
	for _, e := range es {
		if e.Name() != "ultron.exe" && e.Name() != "ultron.exe"+viejo {
			t.Errorf("quedó un resto: %s", e.Name())
		}
	}
}
