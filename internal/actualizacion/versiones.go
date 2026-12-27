// Package actualizacion busca versiones en GitHub, las instala y avisa.
package actualizacion

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

// En Windows, nombre que toma el ejecutable reemplazado hasta poder borrarlo.
const viejo = ".anterior"

const repo = "Diego777rey/ultron-airdrop-cache"

// Version la completa compilar.sh.
var Version = "desarrollo"

// Variables para que los tests usen un servidor propio.
var (
	apiBase      = "https://api.github.com"
	downloadBase = "https://github.com/" + repo + "/releases/download/"
)

type Release struct {
	Version string   `json:"version"`
	Date    string   `json:"date"`
	Notes   []string `json:"notes"`
	url     string
	sha256  string
	size    int64
}

var reVersion = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)$`)

func EsRelease(v string) bool { return reVersion.MatchString(v) }

// newer dice si a es más nueva que b. Una versión de desarrollo es la más vieja.
func newer(a, b string) bool {
	x, y := reVersion.FindStringSubmatch(a), reVersion.FindStringSubmatch(b)
	if x == nil || y == nil {
		return x != nil
	}
	for i := 1; i < 4; i++ {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m > n
		}
	}
	return false
}

func assetName() string {
	if runtime.GOOS == "windows" {
		return "ultron-airdrop-cache-windows.exe"
	}
	return "ultron-airdrop-cache-linux"
}

func get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ultron-airdrop-cache")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("no se pudo conectar con GitHub")
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("GitHub respondió %s", res.Status)
	}
	return res, nil
}

var reAutor = regexp.MustCompile(` by @\S+ in \S+$`)

// fetchReleases trae las versiones publicadas para este sistema, la última primero.
func fetchReleases() ([]Release, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := get(ctx, apiBase+"/repos/"+repo+"/releases?per_page=10")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var raw []struct {
		Tag               string `json:"tag_name"`
		Draft, Prerelease bool
		PublishedAt       time.Time `json:"published_at"`
		Body              string
		Assets            []struct {
			Name, Digest string
			Size         int64
			URL          string `json:"browser_download_url"`
		}
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&raw); err != nil {
		return nil, fmt.Errorf("respuesta inesperada de GitHub")
	}
	out := []Release{}
	for _, r := range raw {
		if r.Draft || r.Prerelease || !EsRelease(r.Tag) {
			continue
		}
		for _, a := range r.Assets {
			if a.Name != assetName() {
				continue
			}
			rel := Release{Version: r.Tag, Date: r.PublishedAt.Local().Format("02/01/2006"), Notes: []string{},
				url: a.URL, sha256: strings.TrimPrefix(a.Digest, "sha256:"), size: a.Size}
			for _, l := range strings.Split(r.Body, "\n") {
				l = strings.TrimSpace(l)
				if strings.HasPrefix(l, "* ") && !strings.Contains(l, "made their first contribution") {
					rel.Notes = append(rel.Notes, reAutor.ReplaceAllString(l[2:], ""))
				}
			}
			out = append(out, rel)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return newer(out[i].Version, out[j].Version) })
	return out, nil
}

func SelfPath() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	p, err = filepath.EvalSymlinks(p)
	return strings.TrimSuffix(strings.TrimSuffix(p, " (deleted)"), viejo), err
}

func versionOf(exe string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, exe, "--version")
	sistema.HideWindow(c)
	b, _ := c.Output()
	return strings.TrimSpace(string(b))
}

type progressReader struct {
	r           io.Reader
	done, total int64
	report      func(string)
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.done += int64(n)
	if p.total > 0 {
		p.report(fmt.Sprintf("Descargando… %d %%", p.done*100/p.total))
	}
	return n, err
}

// install descarga r y reemplaza este ejecutable. Hasta que la descarga no está
// verificada y se comprobó que arranca, el ejecutable actual no se toca.
func install(r Release, report func(string)) error {
	exe, err := SelfPath()
	if err != nil {
		return err
	}
	if !strings.HasPrefix(r.url, downloadBase) || len(r.sha256) != 64 {
		return fmt.Errorf("la versión publicada no se puede verificar")
	}
	tmp, err := os.CreateTemp(filepath.Dir(exe), ".ultron-nueva-*.exe")
	if err != nil {
		return fmt.Errorf("sin permiso para actualizar en %s", filepath.Dir(exe))
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	res, err := get(ctx, r.url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	h := sha256.New()
	src := &progressReader{r: io.LimitReader(res.Body, r.size+1), total: r.size, report: report}
	if _, err := io.Copy(io.MultiWriter(tmp, h), src); err != nil {
		return fmt.Errorf("se cortó la descarga")
	}
	if hex.EncodeToString(h.Sum(nil)) != strings.ToLower(r.sha256) {
		return fmt.Errorf("la descarga llegó dañada: no se cambió nada")
	}
	if err := tmp.Chmod(0o755); err != nil && runtime.GOOS != "windows" {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	report("Instalando…")
	if v := versionOf(tmp.Name()); v != r.Version {
		return fmt.Errorf("la versión nueva no arranca en este equipo: no se cambió nada")
	}
	return replaceExe(tmp.Name(), exe)
}

// Ultima devuelve la última versión si es más nueva que esta.
func Ultima() (*Release, error) {
	rs, err := fetchReleases()
	if err != nil || len(rs) == 0 || !newer(rs[0].Version, Version) {
		return nil, err
	}
	return &rs[0], nil
}

// Actualizar instala la última versión publicada, si es más nueva.
func Actualizar(report func(string)) error {
	r, err := Ultima()
	if err != nil {
		return err
	}
	if r == nil {
		return fmt.Errorf("ya tenés la última versión")
	}
	return install(*r, report)
}
