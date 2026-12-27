package reglas

import (
	"fmt"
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

var (
	shell32   = syscall.NewLazyDLL("shell32.dll")
	pQueryBin = shell32.NewProc("SHQueryRecycleBinW")
	pEmptyBin = shell32.NewProc("SHEmptyRecycleBinW")
)

type binInfo struct {
	cb          uint32
	size, items int64
}
