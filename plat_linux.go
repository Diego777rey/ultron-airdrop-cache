package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
)

func hideWindow(*exec.Cmd) {}

func deviceOf(fi os.FileInfo) uint64 {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Dev)
	}
	return 0
}

func diskUse(fi os.FileInfo) (int64, [2]uint64, uint64) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return fi.Size(), [2]uint64{}, 1
	}
	return st.Blocks * 512, [2]uint64{uint64(st.Dev), st.Ino}, uint64(st.Nlink)
}

// En Linux RemoveAll no sigue enlaces.
func removeTree(p string) error { return os.RemoveAll(p) }

func writable(p string) bool { return syscall.Access(p, 2) == nil }

func diskFree(p string) (free, total int64) {
	var st syscall.Statfs_t
	if syscall.Statfs(p, &st) != nil {
		return
	}
	return int64(st.Bavail) * int64(st.Bsize), int64(st.Blocks) * int64(st.Bsize)
}

var localFS = map[string]bool{"ext4": true, "ext3": true, "btrfs": true, "xfs": true, "f2fs": true,
	"ntfs3": true, "ntfs": true, "fuseblk": true, "exfat": true, "vfat": true}

// defaultRoots: la carpeta personal, los lugares usuales de servidores y los
// discos locales montados. Nunca unidades de red.
func defaultRoots(home string) []string {
	roots := []string{home, "/opt", "/srv", "/var/www", "/usr/local"}
	for _, g := range []string{"/var/lib/tomcat*", "/usr/share/tomcat*"} {
		m, _ := filepath.Glob(g)
		roots = append(roots, m...)
	}
	b, _ := os.ReadFile("/proc/mounts")
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) < 3 || !localFS[f[2]] {
			continue
		}
		m := strings.ReplaceAll(f[1], `\040`, " ")
		if under(m, "/mnt") || under(m, "/media") || under(m, "/run/media") || under(m, home) {
			roots = append(roots, m)
		}
	}
	return roots
}

func snapshot() *usage {
	u := &usage{}
	es, err := os.ReadDir("/proc")
	if err != nil {
		u.unknown = true
		return u
	}
	for _, e := range es {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == os.Getpid() {
			continue
		}
		d := "/proc/" + e.Name()
		comm, _ := os.ReadFile(d + "/comm")
		p := proc{name: strings.TrimSpace(string(comm))}
		if x, err := os.Readlink(d + "/exe"); err == nil {
			u.open = append(u.open, x)
			p.name = filepath.Base(strings.TrimSuffix(x, " (deleted)"))
		}
		if x, err := os.Readlink(d + "/cwd"); err == nil {
			p.cwd = x
			u.open = append(u.open, x)
		}
		cmd, _ := os.ReadFile(d + "/cmdline")
		p.cmd = strings.ReplaceAll(string(cmd), "\x00", " ")
		u.add(p)
		fds, _ := os.ReadDir(d + "/fd")
		for _, f := range fds {
			if x, err := os.Readlink(d + "/fd/" + f.Name()); err == nil && strings.HasPrefix(x, "/") {
				u.open = append(u.open, x)
			}
		}
	}
	return u
}

type cacheDir struct {
	name, path string
	sel        bool
	note       string
}

func userCaches(home string) []cacheDir {
	c := os.Getenv("XDG_CACHE_HOME")
	if c == "" {
		c = filepath.Join(home, ".cache")
	}
	const red = "Se vuelve a descargar cuando haga falta"
	j := filepath.Join
	return []cacheDir{
		{"npm", j(home, ".npm", "_cacache"), true, red},
		{"Yarn", j(c, "yarn"), true, red},
		{"pip", j(c, "pip"), true, red},
		{"Compilador de Go", j(c, "go-build"), true, ""},
		{"TypeScript", j(c, "typescript"), true, red},
		{"node-gyp", j(c, "node-gyp"), true, red},
		{"Electron", j(c, "electron"), true, red},
		{"electron-builder", j(c, "electron-builder"), true, red},
		{"Navegadores de Playwright", j(c, "ms-playwright"), false, "Vas a tener que reinstalarlos con npx playwright install"},
		{"Miniaturas de imágenes", j(c, "thumbnails"), true, ""},
		{"Paquetes de dnf del usuario", j(c, "libdnf5"), true, red},
	}
}

// browserCaches: en Linux ~/.cache solo tiene caché; el perfil está en ~/.config.
// En note va el nombre del proceso.
func browserCaches(home string) []cacheDir {
	c := os.Getenv("XDG_CACHE_HOME")
	if c == "" {
		c = filepath.Join(home, ".cache")
	}
	return []cacheDir{
		{"Google Chrome", filepath.Join(c, "google-chrome"), true, "chrome"},
		{"Chromium", filepath.Join(c, "chromium"), true, "chromium"},
		{"Brave", filepath.Join(c, "BraveSoftware"), true, "brave"},
		{"Microsoft Edge", filepath.Join(c, "microsoft-edge"), true, "msedge"},
		{"Firefox", filepath.Join(c, "mozilla"), true, "firefox"},
	}
}

func (s *Scanner) systemItems() []*Item {
	var out []*Item
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = filepath.Join(s.home, ".local", "share")
	}
	if p := filepath.Join(data, "Trash", "files"); isRealDir(p) {
		out = append(out, &Item{Cat: catSistema, Name: "Papelera", Path: p, root: p, contents: true, IdleDays: -1,
			Selected: true, Note: "Lo que ya tiraste: no se puede recuperar", trashInfo: filepath.Join(data, "Trash", "info")})
	}
	admin := func(name, path string, size int64, args ...string) {
		if size > 0 {
			out = append(out, &Item{Cat: catSistema, Name: name, Path: path, Size: size, IdleDays: -1, Selected: true, admin: os.Geteuid() != 0,
				Note: "Te va a pedir la contraseña", run: func() error { return elevated(args...) }})
		}
	}
	if _, err := exec.LookPath("apt-get"); err == nil {
		var n int64
		debs, _ := filepath.Glob("/var/cache/apt/archives/*.deb")
		for _, f := range debs {
			x, _ := measure(f)
			n += x
		}
		admin("Paquetes descargados de apt", "/var/cache/apt/archives", n, "apt-get", "clean")
	}
	if _, err := exec.LookPath("dnf"); err == nil {
		for _, p := range []string{"/var/cache/libdnf5", "/var/cache/dnf"} {
			if n, _ := measure(p); n >= minSize {
				admin("Paquetes descargados de dnf", p, n, "dnf", "clean", "all")
				break
			}
		}
	}
	c := exec.Command("journalctl", "--disk-usage")
	c.Env = append(os.Environ(), "LC_ALL=C")
	b, _ := c.Output()
	admin("Registros viejos del sistema (deja 200 MB)", "/var/log/journal", journalSize(string(b))-200<<20,
		"journalctl", "--rotate", "--vacuum-size=200M")
	return out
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

func elevated(args ...string) error {
	if os.Geteuid() != 0 {
		args = append([]string{"pkexec"}, args...)
	}
	out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
	var ee *exec.ExitError
	if errors.As(err, &ee) && (ee.ExitCode() == 126 || ee.ExitCode() == 127) {
		return fmt.Errorf("no se dio la autorización")
	}
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Sin aceleración gráfica: con placas viejas la ventana parpadea en Wayland, y
// esta interfaz no la necesita. password-store evita que se abra KWallet.
var browserFlags = []string{"--disable-gpu", "--ozone-platform-hint=auto", "--password-store=basic"}

func browsers() []string {
	var out []string
	for _, b := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "brave-browser"} {
		// Los snap no pueden usar un perfil en ~/.cache.
		if p, err := exec.LookPath(b); err == nil && !strings.HasPrefix(p, "/snap/") {
			out = append(out, p)
		}
	}
	return out
}

func openDefault(url string) error { return exec.Command("xdg-open", url).Start() }

func attachConsole()     {}
func showError(m string) { fmt.Fprintln(os.Stderr, m) }

func askToClose(p *os.Process) { p.Signal(syscall.SIGTERM) }
