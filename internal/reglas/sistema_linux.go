package reglas

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

func delSistema(e limpieza.Entorno) []*limpieza.Item {
	var out []*limpieza.Item
	data := sistema.DataDir(e.Home)
	if p := filepath.Join(data, "Trash", "files"); sistema.IsRealDir(p) {
		out = append(out, &limpieza.Item{Cat: limpieza.CatSistema, Name: "Papelera", Path: p, Root: p, Contents: true, IdleDays: -1,
			Selected: true, Note: "Lo que ya tiraste: no se puede recuperar", TrashInfo: filepath.Join(data, "Trash", "info")})
	}
	admin := func(name, path string, size int64, args ...string) {
		if size > 0 {
			out = append(out, &limpieza.Item{Cat: limpieza.CatSistema, Name: name, Path: path, Size: size, IdleDays: -1, Selected: true, Admin: os.Geteuid() != 0,
				Note: "Te va a pedir la contraseña", Run: func() error { return sistema.Elevated(args...) }})
		}
	}
	if _, err := exec.LookPath("apt-get"); err == nil {
		var n int64
		debs, _ := filepath.Glob("/var/cache/apt/archives/*.deb")
		for _, f := range debs {
			x, _ := limpieza.Measure(f)
			n += x
		}
		admin("Paquetes descargados de apt", "/var/cache/apt/archives", n, "apt-get", "clean")
		before := len(out)
		admin("Paquetes que ya no hacen falta (apt autoremove)", "apt", huerfanosDeApt(salida("apt-get", "--assume-no", "-o", "Debug::NoLocking=1", "autoremove")),
			"apt-get", "-y", "autoremove")
		for _, it := range out[before:] {
			it.Selected, it.Manual, it.Note = false, true, "Desinstala lo que quedó de otros programas. "+it.Note
		}
	}
	if _, err := exec.LookPath("dnf"); err == nil {
		for _, p := range []string{"/var/cache/libdnf5", "/var/cache/dnf"} {
			if n, _ := limpieza.Measure(p); n >= limpieza.MinSize {
				admin("Paquetes descargados de dnf", p, n, "dnf", "clean", "all")
				break
			}
		}
	}
	const fallos = "/var/lib/systemd/coredump"
	n, _ := limpieza.Measure(fallos)
	admin("Informes de fallos de programas", fallos, n, "find", fallos, "-mindepth", "1", "-maxdepth", "1", "-type", "f", "-name", "core.*", "-delete")
	apps, _ := filepath.Glob(filepath.Join(e.Home, ".var", "app", "*", "cache"))
	for _, p := range apps {
		out = append(out, limpieza.Fija(limpieza.CatSistema, "Caché de Flatpak · "+filepath.Base(filepath.Dir(p)), p, true, ""))
	}
	out = append(out, flatpakSinUsar()...)
	admin("Registros viejos del sistema (deja 200 MB)", "/var/log/journal", journalSize(salida("journalctl", "--disk-usage"))-200<<20,
		"journalctl", "--rotate", "--vacuum-size=200M")
	return out
}

var reHuerfanos = regexp.MustCompile(`After this operation, ([\d.,]+ ?[kMGT]?B) disk space will be freed`)

func huerfanosDeApt(s string) int64 {
	if m := reHuerfanos.FindStringSubmatch(s); m != nil {
		return tamanio(m[1])
	}
	return 0
}

var reJournal = regexp.MustCompile(`take up ([\d.]+)([KMGT])`)

func journalSize(s string) int64 {
	m := reJournal.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	f, _ := strconv.ParseFloat(m[1], 64)
	return int64(f * float64(int64(1)<<(10*(1+strings.Index("KMGT", m[2])))))
}
