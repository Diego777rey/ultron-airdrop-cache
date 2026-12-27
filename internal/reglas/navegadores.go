package reglas

import "github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"

type navegador struct {
	name, path, proc string
}

// navegadores: vienen sin marcar, para no obligar a nadie a recargar sus sitios.
func navegadores(e limpieza.Entorno) (out []*limpieza.Item) {
	for _, n := range cachesDeNavegadores(e.Home) {
		it := limpieza.Fija(limpieza.CatSistema, "Caché de "+n.name, n.path, false,
			"Los sitios pueden tardar más en cargar la primera vez. No borra contraseñas ni sesiones")
		it.Proc = n.proc
		out = append(out, it)
	}
	return
}
