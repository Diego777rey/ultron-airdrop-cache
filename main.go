// Ultron Airdrop Cache: encuentra cachés, dependencias y compilaciones viejas,
// muestra cuánto ocupan y las borra con un click.
package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

//go:embed index.html
var page []byte

// La completa compilar.sh.
var version = "desarrollo"

func human(n int64) string {
	f, u := float64(n), []string{"B", "KB", "MB", "GB", "TB"}
	i := 0
	for f >= 1024 && i < 4 {
		f, i = f/1024, i+1
	}
	return fmt.Sprintf("%.1f %s", f, u[i])
}

type app struct {
	mu       sync.Mutex
	home     string
	roots    []string
	token    string
	host     string
	busy     string // "", "scan" o "clean"
	progress string
	days     int
	items    []*Item
	results  []Result
	quit     bool
	clients  int
	lastSeen time.Time
}

func (a *app) scan() []*Item {
	s := &Scanner{home: a.home, tmp: os.TempDir(), roots: a.roots, idleDays: a.days, progress: a.report}
	return s.Scan()
}

func (a *app) report(p string) {
	a.mu.Lock()
	a.progress = p
	a.mu.Unlock()
}

// update instala la última versión publicada, si es más nueva.
func update(report func(string)) error {
	r, err := checkUpdate()
	if err != nil {
		return err
	}
	if r == nil {
		return fmt.Errorf("ya tenés la última versión")
	}
	return install(*r, report)
}

// begin toma el turno: nunca corren dos análisis o limpiezas a la vez.
func (a *app) begin(what string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.busy != "" {
		return false
	}
	a.busy, a.progress = what, ""
	return true
}

func (a *app) auth(h http.HandlerFunc) http.HandlerFunc {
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

func (a *app) routes() http.Handler {
	m := http.NewServeMux()
	html := bytes.ReplaceAll(page, []byte("{{LOGO}}"), []byte("data:image/png;base64,"+base64.StdEncoding.EncodeToString(logo)))
	m.HandleFunc("GET /{$}", a.auth(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(html)
	}))
	m.HandleFunc("GET /api/state", a.auth(func(w http.ResponseWriter, r *http.Request) {
		free, total := diskFree(a.home)
		a.mu.Lock()
		defer a.mu.Unlock()
		json.NewEncoder(w).Encode(map[string]any{"busy": a.busy, "progress": a.progress, "days": a.days,
			"items": a.items, "results": a.results, "updated": a.quit, "free": free, "total": total})
	}))
	m.HandleFunc("GET /api/releases", a.auth(func(w http.ResponseWriter, r *http.Request) {
		rs, err := fetchReleases()
		q := map[string]any{"version": version, "dev": !isRelease(version), "releases": rs,
			"available": len(rs) > 0 && newer(rs[0].Version, version), "notices": isRelease(version) && !loadConfig().SinAvisos}
		if err != nil {
			q["error"] = err.Error()
		}
		json.NewEncoder(w).Encode(q)
	}))
	m.HandleFunc("POST /api/notices", a.auth(func(w http.ResponseWriter, r *http.Request) {
		var q struct{ On bool }
		if json.NewDecoder(r.Body).Decode(&q) != nil || !isRelease(version) {
			http.Error(w, "pedido inválido", http.StatusBadRequest)
			return
		}
		if err := setNotices(q.On); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
	m.HandleFunc("POST /api/update", a.auth(func(w http.ResponseWriter, r *http.Request) {
		if !a.begin("update") {
			http.Error(w, "Esperá a que termine lo que está haciendo", http.StatusConflict)
			return
		}
		go func() {
			err := update(a.report)
			a.mu.Lock()
			defer a.mu.Unlock()
			a.busy = ""
			if err != nil {
				a.results = []Result{{Name: "Actualización", Error: err.Error()}}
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
		a.days, a.items, a.results = q.Days, nil, nil
		a.mu.Unlock()
		go func() {
			items := a.scan()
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
				res := clean(it)
				a.mu.Lock()
				a.results = append(a.results, res)
				a.mu.Unlock()
			}
			a.mu.Lock()
			ok := map[int]bool{}
			for _, r := range a.results {
				ok[r.ID] = r.Error == ""
			}
			var rest []*Item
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

func (a *app) serve(open bool) error {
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
		if isRelease(version) {
			if exe, err := selfPath(); err == nil {
				addMenu(exe)
			}
			if !loadConfig().SinAvisos {
				startNotices()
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
			exe, err := selfPath()
			if err != nil {
				return err
			}
			return launch(exe, os.Args[1:]...)
		}
		if done {
			return nil
		}
	}
}

func main() {
	attachConsole()
	list := flag.Bool("listar", false, "muestra lo encontrado sin borrar nada")
	auto := flag.Bool("limpiar", false, "borra lo recomendado sin abrir la ventana ni preguntar")
	days := flag.Int("dias", 30, "días sin tocar un proyecto para considerarlo viejo")
	folder := flag.String("carpeta", "", "busca proyectos solo en esta carpeta")
	noOpen := flag.Bool("sin-ventana", false, "imprime la dirección en vez de abrir la ventana")
	showVersion := flag.Bool("version", false, "muestra la versión")
	upd := flag.Bool("actualizar", false, "instala la última versión publicada")
	bg := flag.Bool("segundo-plano", false, "espera versiones nuevas y avisa")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	removeOldExe()
	if *bg {
		background()
		return
	}
	if *upd {
		if err := update(func(string) {}); err != nil {
			fmt.Println("No se actualizó:", err)
			os.Exit(1)
		}
		fmt.Println("Actualizado.")
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		showError(err.Error())
		os.Exit(1)
	}
	a := &app{home: home, days: *days, roots: defaultRoots(home)}
	if *folder != "" {
		a.roots = []string{*folder}
	}
	if !*list && !*auto {
		if err := a.serve(!*noOpen); err != nil {
			showError(err.Error())
			os.Exit(1)
		}
		return
	}
	var total int64
	failed := false
	for _, it := range a.scan() {
		if *auto {
			if !it.Selected || it.admin { // sin nadie delante no hay quien ponga la contraseña
				continue
			}
			r := clean(it)
			total += r.Freed
			fmt.Printf("%10s  %s  %s\n", human(r.Freed), it.Path, r.Error)
			failed = failed || r.Error != ""
			continue
		}
		mark := " "
		if it.Selected {
			mark, total = "x", total+it.Size
		}
		fmt.Printf("[%s] %10s  %-30s %s  %s%s\n", mark, human(it.Size), it.Name, it.Path, it.Blocked, it.Note)
	}
	fmt.Println("Total:", human(total))
	if failed {
		os.Exit(1)
	}
}
