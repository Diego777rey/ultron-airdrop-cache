// Package reglas es el catálogo de lo que la aplicación sabe limpiar, un archivo
// por tema. Para sumar una limpieza: escribir la regla y agregarla en Todas.
package reglas

import "github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"

// Todas devuelve las reglas para este sistema operativo.
func Todas() limpieza.Reglas {
	return limpieza.Reglas{
		PorCarpeta: []func(limpieza.Carpeta) []*limpieza.Item{proyectos, worktrees, servidoresJava},
		Fijas:      []func(limpieza.Entorno) []*limpieza.Item{herramientas, contenedores, agentes, navegadores, temporalesJava, delSistema},
	}
}

const seDescarga = "Se vuelve a descargar cuando haga falta"
