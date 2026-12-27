package reglas

import (
	"errors"
	"os/exec"
	"regexp"
	"strings"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
)

// flatpakSinUsar ofrece los componentes que ya no usa ninguna aplicación. Cuáles
// son lo decide flatpak: sin terminal y sin -y, muestra la lista y no borra.
func flatpakSinUsar() (out []*limpieza.Item) {
	if _, err := exec.LookPath("flatpak"); err != nil {
		return
	}
	for _, donde := range []string{"--user", "--system"} {
		n := tamanioFlatpak(salida("flatpak", "uninstall", donde, "--unused"), salida("flatpak", "list", donde, "--columns=ref,size"))
		if n == 0 {
			continue
		}
		it := &limpieza.Item{Cat: limpieza.CatSistema, Name: "Componentes de Flatpak sin usar", Path: "flatpak uninstall " + donde + " --unused",
			Size: n, IdleDays: -1, Selected: true, Admin: donde == "--system", Note: "Tamaño aproximado. " + seDescarga,
			Run: func() error {
				if b, err := exec.Command("flatpak", "uninstall", donde, "--unused", "-y").CombinedOutput(); err != nil {
					return errors.New(strings.TrimSpace(string(b)))
				}
				return nil
			}}
		if it.Admin {
			it.Note += ". Puede pedirte la contraseña"
		}
		out = append(out, it)
	}
	return
}

// Filas como " 1.	   	org.x.Platform	x86_64	24.08	r". La arquitectura
// solo aparece si hay más de una.
var reFilaFlatpak = regexp.MustCompile(`(?m)^\s*\d+\.\s+(\S+)\s+(?:(\S+)\s+)?(\S+)\s+r\s*$`)

func tamanioFlatpak(sinUsar, instalados string) (total int64) {
	filas := reFilaFlatpak.FindAllStringSubmatch(sinUsar, -1)
	for _, l := range strings.Split(instalados, "\n") {
		ref, size, _ := strings.Cut(l, "\t")
		p := strings.Split(ref, "/") // id/arquitectura/rama
		if len(p) != 3 {
			continue
		}
		for _, f := range filas {
			if f[1] == p[0] && (f[2] == "" || f[2] == p[1]) && f[3] == p[2] {
				total += tamanio(size)
				break
			}
		}
	}
	return
}
