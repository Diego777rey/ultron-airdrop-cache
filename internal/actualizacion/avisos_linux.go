package actualizacion

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/logo"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

func replaceExe(tmp, exe string) error { return os.Rename(tmp, exe) }
func RemoveOldExe()                    {}

func home() string { h, _ := os.UserHomeDir(); return h }

func iconPath() string {
	return filepath.Join(sistema.DataDir(home()), "icons", "hicolor", "256x256", "apps", appID+".png")
}

func writeFile(p string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o644)
}

// desktopExec escribe la ruta como pide la especificación de los .desktop.
func desktopExec(exe string) string {
	q := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", `$`, `\\$`, `%`, `%%`).Replace(exe)
	return `"` + q + `"`
}

func autostartPath() string {
	return filepath.Join(sistema.ConfigDir(home()), "autostart", appID+".desktop")
}

// AddMenu pone la aplicación en el menú, con su logo.
func AddMenu(exe string) error {
	if err := writeFile(iconPath(), logo.PNG); err != nil {
		return err
	}
	entry := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=%s\nComment=Libera espacio borrando cachés\nExec=%s\nIcon=%s\nCategories=System;\nStartupWMClass=chrome-127.0.0.1__-Default\n",
		appName, desktopExec(exe), appID)
	return writeFile(filepath.Join(sistema.DataDir(home()), "applications", appID+".desktop"), []byte(entry))
}

func addAutostart(exe string) error {
	entry := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=%s (avisos de versiones)\nExec=%s --segundo-plano\nIcon=%s\nNoDisplay=true\n",
		appName, desktopExec(exe), appID)
	return writeFile(autostartPath(), []byte(entry))
}

func removeAutostart() error {
	if err := os.Remove(autostartPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

var lockFile *os.File

func singleInstance() bool {
	f, err := os.OpenFile(filepath.Join(configDir(), "avisos.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return false
	}
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		f.Close()
		return false
	}
	lockFile = f
	return true
}

// notifyAsk muestra el aviso y espera: true si el usuario hizo click.
func notifyAsk(title, body string) bool {
	out, err := exec.Command("notify-send", "-a", appName, "-i", iconPath(), "-t", "0",
		"--action=default=Actualizar", "--action=actualizar=Actualizar ahora", title, body).Output()
	if err != nil { // notify-send viejo, sin botones
		notifyInfo(title, "Abrí la aplicación para actualizar.")
		return false
	}
	a := strings.TrimSpace(string(out))
	return a == "default" || a == "actualizar"
}

func notifyInfo(title, body string) {
	exec.Command("notify-send", "-a", appName, "-i", iconPath(), title, body).Run()
}
