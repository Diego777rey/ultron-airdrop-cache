package sistema

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func HideWindow(*exec.Cmd) {}

func DeviceOf(fi os.FileInfo) uint64 {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Dev)
	}
	return 0
}

func DiskUse(fi os.FileInfo) (int64, [2]uint64, uint64) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return fi.Size(), [2]uint64{}, 1
	}
	return st.Blocks * 512, [2]uint64{uint64(st.Dev), st.Ino}, uint64(st.Nlink)
}

// En Linux RemoveAll no sigue enlaces.
func RemoveTree(p string) error { return os.RemoveAll(p) }

func Writable(p string) bool { return syscall.Access(p, 2) == nil }

func DiskFree(p string) (free, total int64) {
	var st syscall.Statfs_t
	if syscall.Statfs(p, &st) != nil {
		return
	}
	return int64(st.Bavail) * int64(st.Bsize), int64(st.Blocks) * int64(st.Bsize)
}

var localFS = map[string]bool{"ext4": true, "ext3": true, "btrfs": true, "xfs": true, "f2fs": true,
	"ntfs3": true, "ntfs": true, "fuseblk": true, "exfat": true, "vfat": true}

// DefaultRoots: la carpeta personal, los lugares usuales de servidores y los
// discos locales montados. Nunca unidades de red.
func DefaultRoots(home string) []string {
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
		if Under(m, "/mnt") || Under(m, "/media") || Under(m, "/run/media") || Under(m, home) {
			roots = append(roots, m)
		}
	}
	return roots
}

func Snapshot() *Usage {
	u := &Usage{}
	es, err := os.ReadDir("/proc")
	if err != nil {
		u.Unknown = true
		return u
	}
	for _, e := range es {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == os.Getpid() {
			continue
		}
		d := "/proc/" + e.Name()
		comm, _ := os.ReadFile(d + "/comm")
		p := Proc{Name: strings.TrimSpace(string(comm))}
		if x, err := os.Readlink(d + "/exe"); err == nil {
			u.Open = append(u.Open, x)
			p.Name = filepath.Base(strings.TrimSuffix(x, " (deleted)"))
		}
		if x, err := os.Readlink(d + "/cwd"); err == nil {
			p.Cwd = x
			u.Open = append(u.Open, x)
		}
		cmd, _ := os.ReadFile(d + "/cmdline")
		p.Cmd = strings.ReplaceAll(string(cmd), "\x00", " ")
		u.Add(p)
		fds, _ := os.ReadDir(d + "/fd")
		for _, f := range fds {
			if x, err := os.Readlink(d + "/fd/" + f.Name()); err == nil && strings.HasPrefix(x, "/") {
				u.Open = append(u.Open, x)
			}
		}
	}
	return u
}

func Elevated(args ...string) error {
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

func xdg(env, home string, def ...string) string {
	if v := os.Getenv(env); v != "" {
		return v
	}
	return filepath.Join(append([]string{home}, def...)...)
}

// CacheDir, DataDir y ConfigDir son las carpetas estándar del usuario.
func CacheDir(home string) string  { return xdg("XDG_CACHE_HOME", home, ".cache") }
func DataDir(home string) string   { return xdg("XDG_DATA_HOME", home, ".local", "share") }
func ConfigDir(home string) string { return xdg("XDG_CONFIG_HOME", home, ".config") }
