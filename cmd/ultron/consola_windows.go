package main

import (
	"os"
	"syscall"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

var (
	pAttach     = syscall.NewLazyDLL("kernel32.dll").NewProc("AttachConsole")
	pMessageBox = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
)

// attachConsole permite ver el texto de --listar aunque el .exe sea de ventana.
func attachConsole() {
	if h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE); err == nil && h != 0 && h != syscall.InvalidHandle {
		return
	}
	if r, _, _ := pAttach.Call(^uintptr(0)); r != 0 {
		if f, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
			os.Stdout, os.Stderr = f, f
		}
	}
}

func showError(m string) {
	pMessageBox.Call(0, sistema.UTF16(m), sistema.UTF16("Ultron Airdrop Cache"), 0x10)
}
