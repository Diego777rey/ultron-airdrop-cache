package main

import (
	_ "embed"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

//go:embed logo/logo.png
var logo []byte

const (
	appID   = "ultron-airdrop-cache"
	appName = "Ultron Airdrop Cache"
)

type config struct {
	SinAvisos bool `json:"sinAvisos"`
}

func configDir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	d = filepath.Join(d, appID)
	os.MkdirAll(d, 0o700)
	return d
}

func loadConfig() (c config) {
	b, _ := os.ReadFile(filepath.Join(configDir(), "config.json"))
	json.Unmarshal(b, &c)
	return
}

// setNotices prende o apaga los avisos: el arranque con la sesión y el proceso.
func setNotices(on bool) error {
	b, _ := json.Marshal(config{SinAvisos: !on})
	if err := os.WriteFile(filepath.Join(configDir(), "config.json"), b, 0o600); err != nil {
		return err
	}
	if !on {
		return removeAutostart()
	}
	return startNotices()
}

func startNotices() error {
	exe, err := selfPath()
	if err != nil {
		return err
	}
	if err := addAutostart(exe); err != nil {
		return err
	}
	return launch(exe, "--segundo-plano") // si ya hay uno, el nuevo termina solo
}

func launch(exe string, args ...string) error {
	c := exec.Command(exe, args...)
	hideWindow(c)
	if err := c.Start(); err != nil {
		return err
	}
	return c.Process.Release()
}

// background consulta GitHub cada 6 horas y avisa una vez por día como mucho.
func background() {
	unlock := false
	for i := 0; i < 10 && !unlock; i++ { // al actualizar, espera que salga el anterior
		if unlock = singleInstance(); !unlock {
			time.Sleep(time.Second)
		}
	}
	exe, err := selfPath()
	if !unlock || err != nil || !isRelease(version) {
		return
	}
	var nextCheck, quiet time.Time
	nextCheck = time.Now().Add(20 * time.Second)
	for {
		time.Sleep(5 * time.Second)
		if loadConfig().SinAvisos || !exists(exe) {
			return
		}
		if time.Now().Before(nextCheck) {
			continue
		}
		nextCheck = time.Now().Add(6 * time.Hour)
		// Se pudo haber actualizado desde la ventana: seguir con la versión nueva.
		if v := versionOf(exe); isRelease(v) && v != version {
			launch(exe, "--segundo-plano")
			return
		}
		r, err := checkUpdate()
		if err != nil {
			nextCheck = time.Now().Add(30 * time.Minute)
			continue
		}
		if r == nil || time.Now().Before(quiet) {
			continue
		}
		quiet = time.Now().Add(24 * time.Hour)
		if !notifyAsk("Hay una versión nueva: "+r.Version, "Hacé click para actualizar. Tenés la "+version+".") {
			continue
		}
		if versionOf(exe) != r.Version {
			if err := install(*r, func(string) {}); err != nil {
				notifyInfo("No se pudo actualizar", err.Error())
				quiet = time.Time{}
				continue
			}
		}
		notifyInfo("Actualizado a la "+r.Version, "La próxima vez que abras la aplicación vas a usar la versión nueva.")
		launch(exe, "--segundo-plano")
		return
	}
}
