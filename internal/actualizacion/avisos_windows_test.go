package actualizacion

import (
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestAvisoDeWindows(t *testing.T) {
	if _, err := exec.LookPath("powershell"); err != nil {
		t.Skip("sin PowerShell")
	}
	if click, err := showBalloon("Prueba", "Texto con ñ y 'comillas'", 2*time.Second); err != nil || click {
		t.Fatalf("click=%v err=%v", click, err)
	}
}

func TestArranqueConWindows(t *testing.T) {
	exe := `C:\Mi carpeta\ultron.exe`
	if err := addAutostart(exe); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("reg", "query", runKey, "/v", appID).CombinedOutput()
	removeAutostart()
	if err != nil || !strings.Contains(string(out), `"`+exe+`" --segundo-plano`) {
		t.Fatalf("%v %s", err, out)
	}
	if exec.Command("reg", "query", runKey, "/v", appID).Run() == nil {
		t.Fatal("no se quitó")
	}
}
