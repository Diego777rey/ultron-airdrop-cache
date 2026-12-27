package main

import (
	"fmt"
	"os"
)

func attachConsole() {}

func showError(m string) { fmt.Fprintln(os.Stderr, m) }
