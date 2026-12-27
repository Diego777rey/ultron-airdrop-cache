package reglas

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

// salida ejecuta un comando de consulta, en inglés y con un tope de tiempo.
func salida(name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	c.Env = append(c.Environ(), "LC_ALL=C")
	sistema.HideWindow(c)
	b, _ := c.Output()
	return string(b)
}

var reTamanio = regexp.MustCompile(`^([\d.,]+) ?([kKMGT]?)B`)

// tamanio lee cantidades como "1.112GB (100%)" o "1,234 kB".
func tamanio(s string) int64 {
	// flatpak separa el número con un espacio duro.
	m := reTamanio.FindStringSubmatch(strings.TrimSpace(strings.ReplaceAll(s, "\u00a0", " ")))
	if m == nil {
		return 0
	}
	f, _ := strconv.ParseFloat(strings.ReplaceAll(m[1], ",", ""), 64)
	for range strings.Index(" KMGT", strings.ToUpper(m[2] + " ")[:1]) {
		f *= 1000
	}
	return int64(f)
}

// contenedores ofrece las imágenes que no usa ningún contenedor. Los volúmenes,
// que guardan datos, no se tocan.
func contenedores(limpieza.Entorno) (out []*limpieza.Item) {
	for _, c := range []struct{ name, bin string }{{"Podman", "podman"}, {"Docker", "docker"}} {
		if _, err := exec.LookPath(c.bin); err != nil {
			continue
		}
		if c.bin == "docker" && strings.Contains(salida(c.bin, "--version"), "podman") {
			continue // es podman con otro nombre
		}
		for _, l := range strings.Split(salida(c.bin, "system", "df", "--format", "{{json .}}"), "\n") {
			var d struct{ Type, Reclaimable string }
			if json.Unmarshal([]byte(l), &d) != nil || d.Type != "Images" || tamanio(d.Reclaimable) == 0 {
				continue
			}
			out = append(out, &limpieza.Item{Cat: limpieza.CatUsuario, Name: "Imágenes de " + c.name + " sin usar", Path: c.bin + " image prune -a",
				Size: tamanio(d.Reclaimable), IdleDays: -1, Manual: true,
				Note: "Las que creaste vos y no publicaste no se pueden volver a bajar",
				Run: func() error {
					cmd := exec.Command(c.bin, "image", "prune", "-a", "-f")
					sistema.HideWindow(cmd)
					if b, err := cmd.CombinedOutput(); err != nil {
						return errors.New(strings.TrimSpace(string(b)))
					}
					return nil
				}})
		}
	}
	return
}
