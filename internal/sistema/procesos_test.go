package sistema

import (
	"path/filepath"
	"testing"
)

func TestEnUso(t *testing.T) {
	r := t.TempDir()
	p := filepath.Join(r, "proyecto")
	u := &Usage{}
	u.Add(Proc{Name: "node", Cwd: p + "-otro", Cmd: "node " + p + "-otro" + string(filepath.Separator) + "x"})
	if w := u.InUse(filepath.Join(p, "node_modules"), p); w != "" {
		t.Fatal("confundió un nombre parecido: ", w)
	}
	u.Add(Proc{Name: "java", Cmd: "java -cp " + filepath.Join(p, "target", "classes")})
	if u.InUse(filepath.Join(p, "target"), p) == "" {
		t.Fatal("no detectó el backend corriendo")
	}
}

func TestVentanaPropiaNoEsNavegadorAbierto(t *testing.T) {
	u := &Usage{}
	u.Add(Proc{Name: "chrome", Cmd: "chrome --app=x --user-data-dir=/c/" + MarcaPerfil + "1"})
	if u.Names["chrome"] {
		t.Fatal("nuestra ventana cuenta como navegador abierto")
	}
}
