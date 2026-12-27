package sistema

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	kernel32   = syscall.NewLazyDLL("kernel32.dll")
	pDrives    = kernel32.NewProc("GetLogicalDrives")
	pDriveType = kernel32.NewProc("GetDriveTypeW")
	pDiskFree  = kernel32.NewProc("GetDiskFreeSpaceExW")
)

func UTF16(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	return uintptr(unsafe.Pointer(p))
}

func HideWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

func DeviceOf(os.FileInfo) uint64 { return 0 }

func DiskUse(fi os.FileInfo) (int64, [2]uint64, uint64) {
	if fi.IsDir() {
		return 0, [2]uint64{}, 1
	}
	return fi.Size(), [2]uint64{}, 1
}

// removeTree borra p sin entrar nunca en enlaces ni junctions: quita el enlace
// y deja intacto su destino. os.RemoveAll los sigue en Wine.
func RemoveTree(p string) error {
	fi, err := os.Lstat(p)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var first error
	if fi.IsDir() {
		es, err := os.ReadDir(p)
		first = err
		for _, e := range es {
			if err := RemoveTree(filepath.Join(p, e.Name())); err != nil && first == nil {
				first = err
			}
		}
	}
	if first != nil {
		return first
	}
	return os.Remove(p)
}

// En Windows el permiso real se comprueba al renombrar, antes de borrar nada.
func Writable(string) bool { return true }

func DiskFree(p string) (free, total int64) {
	pDiskFree.Call(UTF16(p), uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)), 0)
	return
}

// DefaultRoots: todos los discos fijos, más los servidores instalados en
// Archivos de programa (que por lo demás no se recorre).
func DefaultRoots(home string) []string {
	roots := []string{home}
	mask, _, _ := pDrives.Call()
	for i := 0; i < 26; i++ {
		d := string(rune('A'+i)) + `:\`
		if mask&(1<<i) != 0 {
			if t, _, _ := pDriveType.Call(UTF16(d)); t == 3 {
				roots = append(roots, d)
			}
		}
	}
	for _, v := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		if pf := os.Getenv(v); pf != "" {
			for _, g := range []string{`Apache Software Foundation\*`, "*omcat*", "*ildfly*", "*ayara*", "*lassfish*", "*etty*"} {
				m, _ := filepath.Glob(filepath.Join(pf, g))
				roots = append(roots, m...)
			}
		}
	}
	return roots
}

func Snapshot() *Usage {
	u := &Usage{}
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command",
		"[Console]::OutputEncoding=[Text.Encoding]::UTF8; ConvertTo-Json -Compress @(Get-CimInstance Win32_Process | Select-Object Name,ExecutablePath,CommandLine)")
	HideWindow(c)
	b, err := c.Output()
	var ps []struct{ Name, ExecutablePath, CommandLine string }
	if err != nil || json.Unmarshal(b, &ps) != nil || len(ps) == 0 {
		u.Unknown = true
		return u
	}
	for _, p := range ps {
		if p.ExecutablePath != "" {
			u.Open = append(u.Open, p.ExecutablePath)
		}
		u.Add(Proc{Name: p.Name, Cmd: p.CommandLine})
	}
	return u
}

func LocalAppData(home string) string {
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		return v
	}
	return filepath.Join(home, "AppData", "Local")
}

// ConfigDir es la carpeta de configuración de los programas.
func ConfigDir(home string) string {
	if v := os.Getenv("APPDATA"); v != "" {
		return v
	}
	return filepath.Join(home, "AppData", "Roaming")
}

// Elevated ejecuta un script de PowerShell pidiendo permiso de administrador.
func Elevated(script string) error {
	raw := []byte{}
	for _, u := range utf16.Encode([]rune(script)) {
		raw = append(raw, byte(u), byte(u>>8))
	}
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command",
		"$ErrorActionPreference='Stop'; $p = Start-Process powershell -Verb RunAs -Wait -PassThru -WindowStyle Hidden -ArgumentList '-NoProfile','-NonInteractive','-EncodedCommand','"+
			base64.StdEncoding.EncodeToString(raw)+"'; exit $p.ExitCode")
	HideWindow(c)
	if err := c.Run(); err != nil {
		return errors.New("no se dio el permiso o Windows no pudo terminar")
	}
	return nil
}
