package reglas

import "testing"

func TestTamanioFlatpak(t *testing.T) {
	const instalados = "org.a.Base/x86_64/1\t5.0\u00a0MB\norg.a.Base/x86_64/2\t7.0\u00a0MB\norg.b.App/x86_64/stable\t9.0\u00a0MB\n"
	const pregunta = "\nProceed with these changes to the user installation? [Y/n]: n\n"
	for sinUsar, want := range map[string]int64{
		"\n\n 1.\t   \torg.a.Base\t1\tr\n" + pregunta:                                           5000000,
		"\n 1.\t   \torg.a.Base\tx86_64\t1\tr\n 2.\t   \torg.a.Base\tx86_64\t2\tr\n" + pregunta: 12000000,
		"Nothing unused to uninstall\n":                                                         0,
	} {
		if n := tamanioFlatpak(sinUsar, instalados); n != want {
			t.Errorf("%q: %d, esperaba %d", sinUsar, n, want)
		}
	}
}
