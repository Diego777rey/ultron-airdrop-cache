package reglas

import "testing"

func TestTamanio(t *testing.T) {
	for s, want := range map[string]int64{"1.112GB (100%)": 1112000000, "1,234 kB": 1234000, "13.0 MB": 13000000, "0B (0%)": 0, "512 B": 512, "": 0, "nada": 0} {
		if n := tamanio(s); n != want {
			t.Errorf("%q: %d, esperaba %d", s, n, want)
		}
	}
}
