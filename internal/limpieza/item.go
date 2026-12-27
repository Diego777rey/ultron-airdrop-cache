// Package limpieza es el motor: recorre los discos, mide, decide qué se puede
// borrar y lo borra. Qué buscar lo dicen las reglas, que llegan de afuera.
package limpieza

import (
	"regexp"
	"time"
)

const (
	CatProyecto = "Cachés de proyectos"
	CatBuild    = "Dependencias y compilaciones"
	CatAgentes  = "Agentes y worktrees"
	CatJava     = "Servidores Java"
	CatUsuario  = "Cachés de herramientas"
	CatSistema  = "Sistema operativo"
)

// Categorias, en el orden en que se muestran.
var Categorias = []string{CatProyecto, CatBuild, CatAgentes, CatJava, CatUsuario, CatSistema}

// MinSize: lo que pesa menos que esto no se muestra.
const MinSize = 1 << 20

const sufijoBorrado = ".ultron-borrando-"

var reResto = regexp.MustCompile(`\.ultron-borrando-\d+$`)

type child struct {
	path string
	size int64
}

// Item es algo que se puede limpiar. O se borra Path entera, o solo lo de
// adentro (Contents, cuando la carpeta tiene que seguir existiendo), o se
// ejecuta Run. Una regla puede devolver carpetas que no existen: se descartan.
type Item struct {
	ID       int    `json:"id"`
	Cat      string `json:"cat"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`     // con Run, lo informa la regla
	IdleDays int    `json:"idleDays"` // -1: no aplica
	Selected bool   `json:"selected"`
	Blocked  string `json:"blocked"` // motivo por el que no se puede borrar
	Note     string `json:"note"`
	Manual   bool   `json:"manual"` // dudoso: hay que marcarlo uno por uno

	Root      string            `json:"-"` // proyecto o servidor dueño, para saber si está en uso
	Contents  bool              `json:"-"`
	OlderThan time.Duration     `json:"-"` // con Contents: solo lo que lleva este tiempo quieto
	Filter    func(string) bool `json:"-"` // con Contents: qué nombres
	Java      bool              `json:"-"` // se bloquea si no se puede saber qué Java corre
	NeedsIdle bool              `json:"-"` // solo se preselecciona si el proyecto está quieto
	MinIdle   int               `json:"-"` // días quieto que hacen falta para preseleccionarlo
	Visitar   bool              `json:"-"` // Path es un proyecto: buscar también adentro
	GitDir    string            `json:"-"`
	Admin     bool              `json:"-"` // pide contraseña
	Proc      string            `json:"-"` // programa que tiene que estar cerrado
	TrashInfo string            `json:"-"` // papelera de Linux: datos de cada archivo tirado
	Check     func() error      `json:"-"` // última comprobación antes de borrar
	Run       func() error      `json:"-"` // reemplaza todo: ni se mide ni se revisa
	Remove    func() error      `json:"-"` // borra Path con cuidados propios, después de revisar

	children []child
}

// Fija arma lo que comparten las cachés que están siempre en el mismo lugar.
func Fija(cat, name, path string, selected bool, note string) *Item {
	return &Item{Cat: cat, Name: name, Path: path, Root: path, Selected: selected, Manual: !selected, Note: note, IdleDays: -1}
}

// Children son las rutas que se van a borrar cuando se vacía una carpeta.
func (it *Item) Children() []string {
	var out []string
	for _, c := range it.children {
		out = append(out, c.path)
	}
	return out
}
