package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func replaceExe(tmp, exe string) error { return os.Rename(tmp, exe) }
func removeOldExe()                    {}

func xdg(env string, def ...string) string {
	if v := os.Getenv(env); v != "" {
		return v
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(append([]string{h}, def...)...)
}

func iconPath() string {
	return filepath.Join(xdg("XDG_DATA_HOME", ".local", "share"), "icons", "hicolor", "256x256", "apps", appID+".png")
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
	return filepath.Join(xdg("XDG_CONFIG_HOME", ".config"), "autostart", appID+".desktop")
}

// addMenu pone la aplicación en el menú, con su logo.
func addMenu(exe string) error {
	if err := writeFile(iconPath(), logo); err != nil {
		return err
	}
	entry := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=%s\nComment=Libera espacio borrando cachés\nExec=%s\nIcon=%s\nCategories=System;\nStartupWMClass=chrome-127.0.0.1__-Default\n",
		appName, desktopExec(exe), appID)
	return writeFile(filepath.Join(xdg("XDG_DATA_HOME", ".local", "share"), "applications", appID+".desktop"), []byte(entry))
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
