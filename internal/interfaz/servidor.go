// Package interfaz es la ventana: un servidor local que solo atiende a la página
// que abre la propia aplicación.
package interfaz

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Diego777rey/ultron-airdrop-cache/internal/actualizacion"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/limpieza"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/logo"
	"github.com/Diego777rey/ultron-airdrop-cache/internal/sistema"
)

var (
	//go:embed index.html
	page string
	//go:embed estilo.css
	css string
	//go:embed app.js
	js string
)

type App struct {
	Home string
	Days int
	Scan func(days int, progress func(string)) []*limpieza.Item

	mu       sync.Mutex
	token    string
	host     string
	busy     string // "", "scan", "clean" o "update"
	progress string
	items    []*limpieza.Item
	results  []limpieza.Result
	quit     bool
	clients  int
	lastSeen time.Time
}

func (a *App) report(p string) {
	a.mu.Lock()
	a.progress = p
	a.mu.Unlock()
}

// begin toma el turno: nunca corren dos análisis o limpiezas a la vez.
func (a *App) begin(what string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.busy != "" {
		return false
	}
	a.busy, a.progress = what, ""
	return true
}

func (a *App) auth(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t := r.Header.Get("X-Token")
		if t == "" && r.Method == http.MethodGet {
			t = r.URL.Query().Get("t")
		}
		if r.Host != a.host || subtle.ConstantTimeCompare([]byte(t), []byte(a.token)) != 1 {
			http.Error(w, "no autorizado", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		h(w, r)
	}
}

func (a *App) routes() http.Handler {
	m := http.NewServeMux()
	html := strings.NewReplacer("{{CSS}}", css, "{{JS}}", js,
		"{{LOGO}}", "data:image/png;base64,"+base64.StdEncoding.EncodeToString(logo.PNG)).Replace(page)
	m.HandleFunc("GET /{$}", a.auth(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, html)
	}))
	m.HandleFunc("GET /api/state", a.auth(func(w http.ResponseWriter, r *http.Request) {
		free, total := sistema.DiskFree(a.Home)
		a.mu.Lock()
		defer a.mu.Unlock()
		json.NewEncoder(w).Encode(map[string]any{"busy": a.busy, "progress": a.progress, "days": a.Days,
			"cats": limpieza.Categorias, "items": a.items, "results": a.results, "updated": a.quit, "free": free, "total": total})
	}))
	m.HandleFunc("GET /api/version", a.auth(func(w http.ResponseWriter, r *http.Request) {
		nueva, err := actualizacion.Ultima()
		q := map[string]any{"version": actualizacion.Version, "dev": !actualizacion.EsRelease(actualizacion.Version),
			"nueva": nueva, "notices": actualizacion.NoticesOn()}
		if err != nil {
			q["error"] = err.Error()
		}
		json.NewEncoder(w).Encode(q)
	}))
	m.HandleFunc("POST /api/notices", a.auth(func(w http.ResponseWriter, r *http.Request) {
		var q struct{ On bool }
		if json.NewDecoder(r.Body).Decode(&q) != nil || !actualizacion.EsRelease(actualizacion.Version) {
			http.Error(w, "pedido inválido", http.StatusBadRequest)
			return
		}
		if err := actualizacion.SetNotices(q.On); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
	m.HandleFunc("POST /api/update", a.auth(func(w http.ResponseWriter, r *http.Request) {
		if !a.begin("update") {
			http.Error(w, "Esperá a que termine lo que está haciendo", http.StatusConflict)
			return
		}
		go func() {
			err := actualizacion.Actualizar(a.report)
			a.mu.Lock()
			defer a.mu.Unlock()
			a.busy = ""
			if err != nil {
				a.results = []limpieza.Result{{Name: "Actualización", Error: err.Error()}}
				return
			}
			a.results, a.quit = nil, true
		}()
		w.WriteHeader(http.StatusAccepted)
	}))
	// Mientras esta conexión siga abierta, la ventana está abierta.
	m.HandleFunc("GET /api/alive", a.auth(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "retry: 1000\n\n")
		w.(http.Flusher).Flush()
		a.mu.Lock()
		a.clients++
		a.mu.Unlock()
		<-r.Context().Done()
		a.mu.Lock()
		a.clients--
		a.lastSeen = time.Now()
		a.mu.Unlock()
	}))
	m.HandleFunc("POST /api/scan", a.auth(func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Days int }
		if json.NewDecoder(r.Body).Decode(&q) != nil || q.Days < 0 {
			http.Error(w, "pedido inválido", http.StatusBadRequest)
			return
		}
		if !a.begin("scan") {
			http.Error(w, "ocupado", http.StatusConflict)
			return
		}
		a.mu.Lock()
		a.Days, a.items, a.results = q.Days, nil, nil
		a.mu.Unlock()
		go func() {
			items := a.Scan(q.Days, a.report)
			a.mu.Lock()
			a.items, a.busy = items, ""
			a.mu.Unlock()
		}()
		w.WriteHeader(http.StatusAccepted)
	}))
	m.HandleFunc("POST /api/clean", a.auth(func(w http.ResponseWriter, r *http.Request) {
		// Se reciben identificadores del último análisis, nunca rutas.
		var q struct{ IDs []int }
		if json.NewDecoder(r.Body).Decode(&q) != nil {
			http.Error(w, "pedido inválido", http.StatusBadRequest)
			return
		}
		if !a.begin("clean") {
			http.Error(w, "ocupado", http.StatusConflict)
			return
		}
		want := map[int]bool{}
		for _, id := range q.IDs {
			want[id] = true
		}
		a.mu.Lock()
		items := a.items
		a.results = nil
		a.mu.Unlock()
		go func() {
			for _, it := range items {
				if !want[it.ID] {
					continue
				}
				a.mu.Lock()
				a.progress = it.Path
				a.mu.Unlock()
				res := limpieza.Clean(it)
				a.mu.Lock()
				a.results = append(a.results, res)
				a.mu.Unlock()
			}
			a.mu.Lock()
			ok := map[int]bool{}
			for _, r := range a.results {
				ok[r.ID] = r.Error == ""
			}
			var rest []*limpieza.Item
			for _, it := range a.items {
				if !ok[it.ID] {
					rest = append(rest, it)
				}
			}
			a.items, a.busy = rest, ""
			a.mu.Unlock()
		}()
		w.WriteHeader(http.StatusAccepted)
	}))
	return m
}

// Serve atiende hasta que se cierra la ventana.
func (a *App) Serve(open bool) error {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	b := make([]byte, 24)
	rand.Read(b)
	a.token, a.host, a.lastSeen = hex.EncodeToString(b), l.Addr().String(), time.Now().Add(2*time.Minute)
	url := "http://" + a.host + "/?t=" + a.token
	go http.Serve(l, a.routes())
	fmt.Println(url)
	if open {
		if actualizacion.EsRelease(actualizacion.Version) {
			if exe, err := actualizacion.SelfPath(); err == nil {
				actualizacion.AddMenu(exe)
			}
			if actualizacion.NoticesOn() {
				actualizacion.StartNotices()
			}
		}
		shut, err := openWindow(url)
		if err != nil {
			return fmt.Errorf("no se pudo abrir la ventana: %w", err)
		}
		defer shut()
	}
	for { // termina solo al cerrar la ventana, nunca a mitad de una limpieza
		time.Sleep(time.Second)
		a.mu.Lock()
		restart := a.quit
		done := a.clients == 0 && a.busy != "clean" && a.busy != "update" && time.Since(a.lastSeen) > 10*time.Second
		a.mu.Unlock()
		if restart {
			time.Sleep(time.Second) // que la página llegue a mostrar el resultado
			exe, err := actualizacion.SelfPath()
			if err != nil {
				return err
			}
			return actualizacion.Launch(exe, os.Args[1:]...)
		}
		if done {
			return nil
		}
	}
}
