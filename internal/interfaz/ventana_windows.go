package interfaz

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

var browserFlags []string

func browsers() []string {
	var out []string
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		for _, b := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			if p := filepath.Join(os.Getenv(v), b); os.Getenv(v) != "" && sistema.Exists(p) {
				out = append(out, p)
			}
		}
	}
	return out
}

func openDefault(url string) error {
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func askToClose(p *os.Process) { p.Kill() }
