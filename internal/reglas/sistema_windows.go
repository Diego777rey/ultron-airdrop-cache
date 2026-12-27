package reglas

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

func delSistema(e limpieza.Entorno) []*limpieza.Item {
	l := sistema.LocalAppData(e.Home)
	var out []*limpieza.Item
	dir := func(name, path string, older time.Duration, note string) {
		if sistema.IsRealDir(path) {
			out = append(out, &limpieza.Item{Cat: limpieza.CatSistema, Name: name, Path: path, Root: path, Contents: true,
				OlderThan: older, Selected: true, IdleDays: -1, Note: note})
		}
	}
	dir("Archivos temporales de Windows", e.Tmp, 7*24*time.Hour, "Solo los que tienen más de 7 días")
	dir("Informes de fallos", filepath.Join(l, "CrashDumps"), 0, "")
	dir("Caché de gráficos (DirectX)", filepath.Join(l, "D3DSCache"), 7*24*time.Hour, "")
	// Lo de Windows Update se detiene, se vacía y se vuelve a iniciar.
	update := filepath.Join(os.Getenv("SystemRoot"), "SoftwareDistribution", "Download")
	if n, _ := limpieza.Measure(update); n > 0 {
		out = append(out, &limpieza.Item{Cat: limpieza.CatSistema, Name: "Descargas de Windows Update", Path: update, Size: n, IdleDays: -1,
			Selected: true, Admin: true, Note: "Te va a pedir permiso de administrador", Run: func() error { return sistema.Elevated(vaciarUpdate) }})
	}
	if it := miniaturas(e.Home); it.Size > 0 {
		out = append(out, it)
	}
	bi := binInfo{}
	bi.cb = uint32(unsafe.Sizeof(bi))
	if r, _, _ := pQueryBin.Call(0, uintptr(unsafe.Pointer(&bi))); r == 0 && bi.size > 0 {
		out = append(out, &limpieza.Item{Cat: limpieza.CatSistema, Name: "Papelera de reciclaje", Path: "Todos los discos", Size: bi.size,
			IdleDays: -1, Selected: true, Note: "Lo que ya tiraste: no se puede recuperar",
			Run: func() error {
				if r, _, _ := pEmptyBin.Call(0, 0, 7); r != 0 {
					return fmt.Errorf("Windows no pudo vaciar la papelera (0x%x)", r)
				}
				return nil
			}})
	}
	return out
}

const vaciarUpdate = `$ErrorActionPreference = 'Stop'
$dir = Join-Path $env:SystemRoot 'SoftwareDistribution\Download'
$activos = Get-Service wuauserv,bits | Where-Object Status -eq 'Running'
try {
  Stop-Service wuauserv,bits -Force
  Get-ChildItem -LiteralPath $dir -Force | Remove-Item -Recurse -Force
} finally {
  $activos | Start-Service
}`

var (
	shell32   = syscall.NewLazyDLL("shell32.dll")
	pQueryBin = shell32.NewProc("SHQueryRecycleBinW")
	pEmptyBin = shell32.NewProc("SHEmptyRecycleBinW")
)

type binInfo struct {
	cb          uint32
	size, items int64
}
