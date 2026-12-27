package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32    = syscall.NewLazyDLL("kernel32.dll")
	shell32     = syscall.NewLazyDLL("shell32.dll")
	user32      = syscall.NewLazyDLL("user32.dll")
	pDrives     = kernel32.NewProc("GetLogicalDrives")
	pDriveType  = kernel32.NewProc("GetDriveTypeW")
	pDiskFree   = kernel32.NewProc("GetDiskFreeSpaceExW")
	pAttach     = kernel32.NewProc("AttachConsole")
	pQueryBin   = shell32.NewProc("SHQueryRecycleBinW")
	pEmptyBin   = shell32.NewProc("SHEmptyRecycleBinW")
	pMessageBox = user32.NewProc("MessageBoxW")
)

func utf16(s string) uintptr {
	p, _ := syscall.UTF16PtrFromString(s)
	return uintptr(unsafe.Pointer(p))
}

func hideWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

func deviceOf(os.FileInfo) uint64 { return 0 }

func diskUse(fi os.FileInfo) (int64, [2]uint64, uint64) {
	if fi.IsDir() {
		return 0, [2]uint64{}, 1
	}
	return fi.Size(), [2]uint64{}, 1
}

// removeTree borra p sin entrar nunca en enlaces ni junctions: quita el enlace
// y deja intacto su destino. os.RemoveAll los sigue en Wine.
func removeTree(p string) error {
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
			if err := removeTree(filepath.Join(p, e.Name())); err != nil && first == nil {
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
func writable(string) bool { return true }

func diskFree(p string) (free, total int64) {
	pDiskFree.Call(utf16(p), uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)), 0)
	return
}

// defaultRoots: todos los discos fijos, más los servidores instalados en
// Archivos de programa (que por lo demás no se recorre).
func defaultRoots(home string) []string {
	roots := []string{home}
	mask, _, _ := pDrives.Call()
	for i := 0; i < 26; i++ {
		d := string(rune('A'+i)) + `:\`
		if mask&(1<<i) != 0 {
			if t, _, _ := pDriveType.Call(utf16(d)); t == 3 {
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

func snapshot() *usage {
	u := &usage{}
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command",
		"[Console]::OutputEncoding=[Text.Encoding]::UTF8; ConvertTo-Json -Compress @(Get-CimInstance Win32_Process | Select-Object Name,ExecutablePath,CommandLine)")
	hideWindow(c)
	b, err := c.Output()
	var ps []struct{ Name, ExecutablePath, CommandLine string }
	if err != nil || json.Unmarshal(b, &ps) != nil || len(ps) == 0 {
		u.unknown = true
		return u
	}
	for _, p := range ps {
		if p.ExecutablePath != "" {
			u.open = append(u.open, p.ExecutablePath)
		}
		u.add(proc{name: p.Name, cmd: p.CommandLine})
	}
	return u
}

type cacheDir struct {
	name, path string
	sel        bool
	note       string
}

func localAppData(home string) string {
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		return v
	}
	return filepath.Join(home, "AppData", "Local")
}

func userCaches(home string) []cacheDir {
	l := localAppData(home)
	const red = "Se vuelve a descargar cuando haga falta"
	j := filepath.Join
	return []cacheDir{
		{"npm", j(l, "npm-cache", "_cacache"), true, red},
		{"Yarn", j(l, "Yarn", "Cache"), true, red},
		{"pip", j(l, "pip", "cache"), true, red},
		{"Compilador de Go", j(l, "go-build"), true, ""},
		{"node-gyp", j(l, "node-gyp", "Cache"), true, red},
		{"Electron", j(l, "electron", "Cache"), true, red},
		{"electron-builder", j(l, "electron-builder", "Cache"), true, red},
		{"Navegadores de Playwright", j(l, "ms-playwright"), false, "Vas a tener que reinstalarlos con npx playwright install"},
	}
}

// browserCaches: en Windows la caché está dentro del perfil, así que se toman
// solo esas subcarpetas. En note va el nombre del proceso.
func browserCaches(home string) []cacheDir {
	l := localAppData(home)
	var out []cacheDir
	add := func(name, proc string, pattern ...string) {
		m, _ := filepath.Glob(filepath.Join(append([]string{l}, pattern...)...))
		for _, p := range m {
			out = append(out, cacheDir{name, p, true, proc})
		}
	}
	for _, d := range []string{"Cache", "Code Cache", "GPUCache"} {
		add("Google Chrome", "chrome", "Google", "Chrome", "User Data", "*", d)
		add("Microsoft Edge", "msedge", "Microsoft", "Edge", "User Data", "*", d)
		add("Brave", "brave", "BraveSoftware", "Brave-Browser", "User Data", "*", d)
	}
	add("Firefox", "firefox", "Mozilla", "Firefox", "Profiles", "*", "cache2")
	return out
}

type binInfo struct {
	cb          uint32
	size, items int64
}

func (s *Scanner) systemItems() []*Item {
	l := localAppData(s.home)
	var out []*Item
	dir := func(name, path string, older time.Duration, note string) {
		if isRealDir(path) {
			out = append(out, &Item{Cat: catSistema, Name: name, Path: path, root: path, contents: true,
				olderThan: older, Selected: true, IdleDays: -1, Note: note})
		}
	}
	dir("Archivos temporales de Windows", s.tmp, 7*24*time.Hour, "Solo los que tienen más de 7 días")
	dir("Informes de fallos", filepath.Join(l, "CrashDumps"), 0, "")
	dir("Caché de gráficos (DirectX)", filepath.Join(l, "D3DSCache"), 7*24*time.Hour, "")
	bi := binInfo{}
	bi.cb = uint32(unsafe.Sizeof(bi))
	if r, _, _ := pQueryBin.Call(0, uintptr(unsafe.Pointer(&bi))); r == 0 && bi.size > 0 {
		out = append(out, &Item{Cat: catSistema, Name: "Papelera de reciclaje", Path: "Todos los discos", Size: bi.size,
			IdleDays: -1, Selected: true, Note: "Lo que ya tiraste: no se puede recuperar",
			run: func() error {
				if r, _, _ := pEmptyBin.Call(0, 0, 7); r != 0 {
					return fmt.Errorf("Windows no pudo vaciar la papelera (0x%x)", r)
				}
				return nil
			}})
	}
	return out
}

var browserFlags []string

func browsers() []string {
	var out []string
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		for _, b := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			if p := filepath.Join(os.Getenv(v), b); os.Getenv(v) != "" && exists(p) {
				out = append(out, p)
			}
		}
	}
	return out
}

func openDefault(url string) error {
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

// attachConsole permite ver el texto de --listar aunque el .exe sea de ventana.
func attachConsole() {
	if h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE); err == nil && h != 0 && h != syscall.InvalidHandle {
		return
	}
	if r, _, _ := pAttach.Call(^uintptr(0)); r != 0 {
		if f, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
			os.Stdout, os.Stderr = f, f
		}
	}
}

func showError(m string) { pMessageBox.Call(0, utf16(m), utf16("Ultron Airdrop Cache"), 0x10) }

func askToClose(p *os.Process) { p.Kill() }
