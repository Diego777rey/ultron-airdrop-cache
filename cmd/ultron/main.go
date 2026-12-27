// Ultron Airdrop Cache: encuentra cachés, dependencias y compilaciones viejas,
// muestra cuánto ocupan y las borra con un click.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/actualizacion"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/interfaz"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/reglas"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

func human(n int64) string {
	f, u := float64(n), []string{"B", "KB", "MB", "GB", "TB"}
	i := 0
	for f >= 1024 && i < 4 {
		f, i = f/1024, i+1
	}
	return fmt.Sprintf("%.1f %s", f, u[i])
}

func main() {
	attachConsole()
	list := flag.Bool("listar", false, "muestra lo encontrado sin borrar nada")
	auto := flag.Bool("limpiar", false, "borra lo recomendado sin abrir la ventana ni preguntar")
	days := flag.Int("dias", 30, "días sin tocar un proyecto para considerarlo viejo")
	folder := flag.String("carpeta", "", "busca proyectos solo en esta carpeta")
	noOpen := flag.Bool("sin-ventana", false, "imprime la dirección en vez de abrir la ventana")
	showVersion := flag.Bool("version", false, "muestra la versión")
	upd := flag.Bool("actualizar", false, "instala la última versión publicada")
	bg := flag.Bool("segundo-plano", false, "espera versiones nuevas y avisa")
	flag.Parse()
	if *showVersion {
		fmt.Println(actualizacion.Version)
		return
	}
	actualizacion.RemoveOldExe()
	if *bg {
		actualizacion.Background()
		return
	}
	if *upd {
		if err := actualizacion.Actualizar(func(string) {}); err != nil {
			fmt.Println("No se actualizó:", err)
			os.Exit(1)
		}
		fmt.Println("Actualizado.")
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		showError(err.Error())
		os.Exit(1)
	}
	roots := sistema.DefaultRoots(home)
	if *folder != "" {
		roots = []string{*folder}
	}
	scan := func(days int, progress func(string)) []*limpieza.Item {
		s := &limpieza.Scanner{Entorno: limpieza.Entorno{Home: home, Tmp: os.TempDir()}, Reglas: reglas.Todas(),
			Roots: roots, IdleDays: days, Progress: progress}
		return s.Scan()
	}
	if !*list && !*auto {
		app := &interfaz.App{Home: home, Days: *days, Scan: scan}
		if err := app.Serve(!*noOpen); err != nil {
			showError(err.Error())
			os.Exit(1)
		}
		return
	}
	var total int64
	failed := false
	for _, it := range scan(*days, nil) {
		if *auto {
			if !it.Selected || it.Admin { // sin nadie delante no hay quien ponga la contraseña
				continue
			}
			r := limpieza.Clean(it)
			total += r.Freed
			fmt.Printf("%10s  %s  %s\n", human(r.Freed), it.Path, r.Error)
			failed = failed || r.Error != ""
			continue
		}
		mark := " "
		if it.Selected {
			mark, total = "x", total+it.Size
		}
		fmt.Printf("[%s] %10s  %-30s %s  %s%s\n", mark, human(it.Size), it.Name, it.Path, it.Blocked, it.Note)
	}
	fmt.Println("Total:", human(total))
	if failed {
		os.Exit(1)
	}
}
