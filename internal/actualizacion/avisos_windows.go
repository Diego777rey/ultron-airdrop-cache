package actualizacion

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

// replaceExe: Windows no deja pisar un .exe abierto, pero sí renombrarlo.
func replaceExe(tmp, exe string) error {
	os.Remove(exe + viejo)
	if err := os.Rename(exe, exe+viejo); err != nil {
		return fmt.Errorf("no se pudo reemplazar el ejecutable: %w", err)
	}
	if err := os.Rename(tmp, exe); err != nil {
		os.Rename(exe+viejo, exe)
		return fmt.Errorf("no se pudo reemplazar el ejecutable: %w", err)
	}
	return nil
}

func RemoveOldExe() {
	if exe, err := SelfPath(); err == nil && sistema.Exists(exe+viejo) {
		go func() {
			for i := 0; i < 20 && os.Remove(exe+viejo) != nil; i++ {
				time.Sleep(time.Second)
			}
		}()
	}
}

const runKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`

func AddMenu(string) error { return nil }

func addAutostart(exe string) error {
	c := exec.Command("reg", "add", runKey, "/v", appID, "/t", "REG_SZ", "/d", `"`+exe+`" --segundo-plano`, "/f")
	sistema.HideWindow(c)
	return c.Run()
}

func removeAutostart() error {
	c := exec.Command("reg", "delete", runKey, "/v", appID, "/f")
	sistema.HideWindow(c)
	c.Run() // falla si no estaba
	return nil
}

var pMutex = syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW")

func singleInstance() bool {
	h, _, err := pMutex.Call(0, 0, sistema.UTF16(`Local\`+appID))
	if h == 0 {
		return false
	}
	if err == syscall.ERROR_ALREADY_EXISTS {
		syscall.CloseHandle(syscall.Handle(h))
		return false
	}
	return true
}

// El ícono queda en la bandeja hasta que se hace click en él o en el aviso.
const balloon = `Add-Type -AssemblyName System.Windows.Forms,System.Drawing
$n = New-Object System.Windows.Forms.NotifyIcon
$n.Icon = [System.Drawing.Icon]::ExtractAssociatedIcon($env:ULTRON_EXE)
$n.Text = 'Ultron Airdrop Cache'
$n.Visible = $true
$click = { [Console]::Out.WriteLine('click'); [System.Windows.Forms.Application]::ExitThread() }
$n.add_BalloonTipClicked($click)
$n.add_MouseClick($click)
$t = New-Object System.Windows.Forms.Timer
$t.Interval = [int]$env:ULTRON_MS
$t.add_Tick({ [System.Windows.Forms.Application]::ExitThread() })
$t.Start()
$n.ShowBalloonTip(20000, $env:ULTRON_TITLE, $env:ULTRON_BODY, 'None')
[System.Windows.Forms.Application]::Run()
$n.Dispose()`

func showBalloon(title, body string, wait time.Duration) (bool, error) {
	exe, _ := SelfPath()
	c := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-STA", "-Command", balloon)
	c.Env = append(os.Environ(), "ULTRON_EXE="+exe, "ULTRON_TITLE="+title, "ULTRON_BODY="+body,
		fmt.Sprint("ULTRON_MS=", wait.Milliseconds()))
	sistema.HideWindow(c)
	var errs strings.Builder
	c.Stderr = &errs
	out, err := c.Output()
	if err == nil && errs.Len() > 0 {
		err = fmt.Errorf("%s", errs.String())
	}
	return strings.Contains(string(out), "click"), err
}

func notifyAsk(title, body string) bool {
	ok, _ := showBalloon(title, body, 24*time.Hour)
	return ok
}

func notifyInfo(title, body string) { showBalloon(title, body, 20*time.Second) }
