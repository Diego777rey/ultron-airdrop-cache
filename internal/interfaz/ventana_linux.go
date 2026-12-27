package interfaz

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
)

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

func askToClose(p *os.Process) { p.Signal(syscall.SIGTERM) }
