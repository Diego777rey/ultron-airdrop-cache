package reglas

import "testing"

func TestHuerfanosDeApt(t *testing.T) {
	if n := huerfanosDeApt("0 upgraded, 3 to remove.\nAfter this operation, 13.0 MB disk space will be freed.\nDo you want to continue? [Y/n] N\n"); n != 13000000 {
		t.Error(n)
	}
	if n := huerfanosDeApt("0 upgraded, 0 newly installed, 0 to remove\n"); n != 0 {
		t.Error(n)
	}
}
