package interfaz

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

// openWindow abre la interfaz con un perfil de navegador propio y descartable.
// Así las opciones se respetan aunque el navegador ya esté abierto, y la
// ventana no cuenta como "navegador en uso". shut la cierra y borra el perfil.
func openWindow(url string) (shut func(), err error) {
	nothing := func() {}
	base, err := os.UserCacheDir()
	if err != nil {
		return nothing, openDefault(url)
	}
	base = filepath.Join(base, "ultron-airdrop-cache")
	if os.MkdirAll(base, 0o700) != nil {
		return nothing, openDefault(url)
	}
	es, _ := os.ReadDir(base) // perfiles que quedaron de un cierre forzado
	for _, e := range es {
		if fi, err := e.Info(); err == nil && strings.HasPrefix(e.Name(), sistema.MarcaPerfil) && time.Since(fi.ModTime()) > 24*time.Hour {
			sistema.RemoveTree(filepath.Join(base, e.Name()))
		}
	}
	for _, b := range browsers() {
		profile, err := os.MkdirTemp(base, sistema.MarcaPerfil)
		if err != nil {
			break
		}
		args := append([]string{"--app=" + url, "--user-data-dir=" + profile, "--window-size=980,820",
			"--no-first-run", "--no-default-browser-check", "--disable-extensions",
			"--disable-background-networking", "--disable-sync"}, browserFlags...)
		c := exec.Command(b, args...)
		if c.Start() != nil {
			sistema.RemoveTree(profile)
			continue
		}
		done := make(chan error, 1)
		go func() { done <- c.Wait() }()
		select {
		case err := <-done:
			if err != nil { // no pudo arrancar: probar el siguiente
				sistema.RemoveTree(profile)
				continue
			}
			done <- nil
		case <-time.After(3 * time.Second):
		}
		return func() {
			askToClose(c.Process) // si ya se cerró no pasa nada
			select {
			case <-done:
			case <-time.After(5 * time.Second):
			}
			for i := 0; i < 10 && sistema.RemoveTree(profile) != nil; i++ {
				time.Sleep(300 * time.Millisecond)
			}
		}, nil
	}
	return nothing, openDefault(url)
}
