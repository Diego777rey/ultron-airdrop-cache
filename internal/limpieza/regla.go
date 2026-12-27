package limpieza

// Nombres es el conjunto de nombres que hay en una carpeta.
type Nombres map[string]bool

func (n Nombres) Any(names ...string) bool {
	for _, x := range names {
		if n[x] {
			return true
		}
	}
	return false
}

// Carpeta es cada carpeta que se recorre.
type Carpeta struct {
	Dir     string
	Nombres Nombres
	GitRoot string // repositorio que la contiene, si hay
}

// Root es el proyecto completo: el repositorio o, si no hay, la carpeta.
func (c Carpeta) Root() string {
	if c.GitRoot != "" {
		return c.GitRoot
	}
	return c.Dir
}

// Entorno es lo que necesita una regla para ubicar carpetas fijas.
type Entorno struct {
	Home, Tmp string
}

// Reglas es el catálogo de lo que se sabe limpiar.
type Reglas struct {
	PorCarpeta []func(Carpeta) []*Item // miran cada carpeta recorrida
	Fijas      []func(Entorno) []*Item // van directo a un lugar conocido
}
