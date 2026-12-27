package interfaz

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPIExigeToken(t *testing.T) {
	a := &App{token: "bueno", host: "127.0.0.1:1"}
	for _, c := range []struct {
		host, tok string
		want      int
	}{{"127.0.0.1:1", "malo", 403}, {"127.0.0.1:1", "", 403}, {"evil.com", "bueno", 403}, {"127.0.0.1:1", "bueno", 202}} {
		r := httptest.NewRequest("POST", "/api/clean", strings.NewReader(`{"ids":[]}`))
		r.Host = c.host
		r.Header.Set("X-Token", c.tok)
		w := httptest.NewRecorder()
		a.routes().ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%+v: %d", c, w.Code)
		}
	}
}
