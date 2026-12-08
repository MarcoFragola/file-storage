package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web/index.html web/estilos.css web/interfaz.js web/juego.js web/kyndora.png web/file-storage.ico web/rebote.html
var assets embed.FS

type scanStatus struct {
	Phase     string       `json:"phase"`
	Job       string       `json:"job,omitempty"`
	Path      string       `json:"path,omitempty"`
	Started   int64        `json:"started,omitempty"`
	Revision  uint64       `json:"revision"`
	Error     string       `json:"error,omitempty"`
	Result    *scanSummary `json:"result,omitempty"`
	Duplicate bool         `json:"duplicate"`
}

type application struct {
	mu          sync.RWMutex
	status      scanStatus
	data        *catalogue
	groups      *duplicates
	cancel      context.CancelFunc
	done        chan struct{}
	installLock sync.Mutex
	drives      []string
	volume      string
	folders     []knownFolder
	engine      string
	history     string
	lifetime    context.Context
}

func main() {
	noBrowser := flag.Bool("no-browser", false, "start without opening the default browser")
	engine := flag.String("motor", "", "path to the official WinDirStat x64 executable for development")
	history := flag.String("historial", "", "override the local history directory")
	flag.Parse()
	if err := serve(*noBrowser, *engine, *history); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if !*noBrowser {
			showStartupError(err)
		}
		os.Exit(1)
	}
}

func serve(noBrowser bool, engine, history string) error {
	if engine == "" {
		executable, err := os.Executable()
		if err != nil {
			return err
		}
		engine = filepath.Join(filepath.Dir(executable), "motor", "WinDirStat.exe")
	}
	driverPath, err := filepath.Abs(engine)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	host := listener.Addr().String()
	origin := "http://" + host
	lifetime, shutdown := context.WithCancel(context.Background())
	defer shutdown()
	sessions := browserSessions{grace: 3 * time.Second, done: lifetime.Done(), shutdown: shutdown}
	home, _ := os.UserHomeDir()
	if history == "" {
		if local, err := os.UserCacheDir(); err == nil {
			history = filepath.Join(local, "File Storage", "Historial")
		}
	}
	app := &application{
		status: scanStatus{Phase: "idle"}, volume: systemVolume(home), drives: localDrives(), engine: driverPath,
		folders: windowsKnownFolders(), history: history,
		lifetime: lifetime,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", asset("index.html", "text/html; charset=utf-8"))
	mux.HandleFunc("GET /estilos.css", asset("estilos.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /interfaz.js", asset("interfaz.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("GET /juego.js", asset("juego.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("GET /kyndora.png", asset("kyndora.png", "image/png"))
	mux.HandleFunc("GET /file-storage.ico", asset("file-storage.ico", "image/x-icon"))
	bouncePage := asset("rebote.html", "text/html; charset=utf-8")
	mux.HandleFunc("GET /rebote.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'self'; sandbox allow-scripts")
		bouncePage(w, r)
	})
	mux.HandleFunc("GET /api/configuracion", app.configuration)
	mux.HandleFunc("GET /api/sesion", sessions.watch)
	mux.HandleFunc("GET /api/estado", app.state)
	mux.HandleFunc("GET /api/resultados", app.results)
	mux.HandleFunc("POST /api/iniciar", app.start)
	mux.HandleFunc("POST /api/duplicados", app.start)
	mux.HandleFunc("POST /api/cancelar", app.cancelScan)
	mux.HandleFunc("POST /api/carpetas", app.browseFolder)
	mux.HandleFunc("POST /api/acceso-directo", app.installShortcut)
	mux.HandleFunc("POST /api/abrir", app.open)
	mux.HandleFunc("POST /api/salir", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
		shutdown()
	})
	server := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Host != host || (r.Method == http.MethodPost && r.Header.Get("Origin") != origin) {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; frame-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
			mux.ServeHTTP(w, r)
		}),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       45 * time.Second,
	}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	fmt.Println(origin)
	if !noBrowser {
		sessions.waitForFirstTab(time.Minute)
		if err := openTarget(origin); err != nil {
			return fmt.Errorf("No se pudo abrir el navegador / Could not open the browser: %w", err)
		}
	}
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	defer signal.Stop(interrupt)
	select {
	case err := <-failed:
		return err
	case <-interrupt:
		shutdown()
	case <-lifetime.Done():
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if done := app.stopScan(); done != nil {
		select {
		case <-done:
		case <-ctx.Done():
		}
	}
	return server.Shutdown(ctx)
}

func asset(name, contentType string) http.HandlerFunc {
	data, err := assets.ReadFile("web/" + name)
	if err != nil {
		panic(err)
	}
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write(data)
	}
}

func reply(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(payload)
}

func decode(w http.ResponseWriter, r *http.Request, payload any) bool {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") ||
		json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(payload) != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return false
	}
	return true
}

func (a *application) configuration(w http.ResponseWriter, _ *http.Request) {
	reply(w, struct {
		Volume     string        `json:"volume"`
		Drives     []string      `json:"drives"`
		Folders    []knownFolder `json:"folders"`
		CanInstall bool          `json:"canInstall"`
		Version    string        `json:"version"`
	}{a.volume, a.drives, a.folders, releaseVersion != "dev", releaseVersion})
}

func (a *application) state(w http.ResponseWriter, _ *http.Request) {
	a.mu.RLock()
	current := a.status
	a.mu.RUnlock()
	reply(w, current)
}

func (a *application) start(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Path     string
		Revision uint64
	}
	if !decode(w, r, &request) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.lifetime.Err() != nil {
		http.Error(w, "File Storage is closing", http.StatusServiceUnavailable)
		return
	}
	if a.cancel != nil {
		http.Error(w, "Scan already running", http.StatusConflict)
		return
	}
	initial := a.status
	if r.URL.Path == "/api/duplicados" {
		if a.data == nil || request.Revision != initial.Revision {
			http.Error(w, "Results unavailable", http.StatusConflict)
			return
		}
		initial.Job = "duplicates"
	} else {
		initial = scanStatus{Job: "scan", Path: filepath.Clean(request.Path), Revision: initial.Revision + 1}
		a.data, a.groups = nil, nil
	}
	initial.Phase, initial.Error, initial.Started = "running", "", time.Now().UnixMilli()
	ctx, cancel := context.WithCancel(a.lifetime)
	done := make(chan struct{})
	a.status, a.cancel, a.done = initial, cancel, done
	go a.scan(ctx, cancel, done, initial)
	reply(w, initial)
}

func (a *application) scan(ctx context.Context, cancel context.CancelFunc, done chan struct{}, initial scanStatus) {
	defer close(done)
	defer cancel()
	var parsed *catalogue
	var groups *duplicates
	err := runEngine(ctx, a.engine, initial.Path, initial.Job == "duplicates", func(path string) error {
		a.mu.Lock()
		a.status.Phase = "reading"
		a.mu.Unlock()
		report, err := os.Open(path)
		if err != nil {
			return err
		}
		defer report.Close()
		if initial.Job == "duplicates" {
			groups, err = importDuplicates(ctx, initial.Path, report)
		} else {
			parsed, err = importScan(ctx, initial.Path, report)
		}
		return err
	})

	historySaved := false
	if err == nil && parsed != nil && ctx.Err() == nil {
		parsed.addAliases(a.folders)
		a.mu.Lock()
		a.status.Phase = "saving"
		a.mu.Unlock()
		historyErr := recordHistory(ctx, a.history, parsed, time.Now())
		historySaved = historyErr == nil
		if historyErr != nil && ctx.Err() == nil {
			parsed.summary.HistoryError = true
			fmt.Fprintln(os.Stderr, historyErr)
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cancel, a.done = nil, nil
	switch {
	case ctx.Err() != nil && !historySaved:
		a.status.Phase = "cancelled"
	case err != nil:
		a.status.Phase, a.status.Error = "error", engineErrorCode(err)
		fmt.Fprintln(os.Stderr, err)
	case parsed != nil:
		a.data, a.status.Result = parsed, &parsed.summary
		a.status.Phase = "ready"
	case groups != nil:
		a.groups, a.status.Duplicate = groups, true
		a.status.Phase = "ready"
	}
}

func (a *application) stopScan() <-chan struct{} {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.cancel != nil {
		a.cancel()
	}
	return a.done
}

func (a *application) cancelScan(w http.ResponseWriter, _ *http.Request) {
	a.stopScan()
	w.WriteHeader(http.StatusNoContent)
}

func (a *application) results(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	revision, _ := strconv.ParseUint(query.Get("revision"), 10, 64)
	a.mu.RLock()
	current, entries, groups := a.status, a.data, a.groups
	a.mu.RUnlock()
	if entries == nil || revision != current.Revision {
		http.Error(w, "Results unavailable", http.StatusConflict)
		return
	}

	page, _ := strconv.Atoi(query.Get("page"))
	parent, _ := strconv.Atoi(query.Get("parent"))
	logical := query.Get("size") == "logical"
	order := query.Get("order")
	switch query.Get("view") {
	case "tree", "map":
		var result resultPage
		var ok bool
		period := query.Get("compare")
		if period != "" && query.Get("view") == "tree" {
			diff, err := entries.compare(r.Context(), period, a.folders)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				http.Error(w, "Comparison unavailable", http.StatusUnprocessableEntity)
				return
			}
			result, ok = diff.browse(parent, logical, order, query.Get("direction"), query.Get("changes") == "1", page)
		} else {
			result, ok = entries.browse(parent, query.Get("view") == "map", logical, order == "ascending", page)
		}
		if !ok {
			http.Error(w, "Not a folder", http.StatusNotFound)
			return
		}
		reply(w, result)
	case "search":
		minimum, _ := strconv.ParseUint(query.Get("min"), 10, 64)
		// Saturation prevents a pasted value from wrapping around when converted to bytes.
		minimum = min(minimum, ^uint64(0)/(1024*1024)) * (1024 * 1024)
		result := entries.search(r.Context(), searchKey(strings.TrimSpace(query.Get("q"))), query.Get("kind"), minimum, logical, order == "ascending", page)
		reply(w, result)
	case "duplicates":
		if groups == nil {
			http.Error(w, "Results unavailable", http.StatusConflict)
			return
		}
		reply(w, groups.page(page))
	case "copies":
		group, err := strconv.Atoi(query.Get("group"))
		if groups == nil || err != nil {
			http.Error(w, "Results unavailable", http.StatusConflict)
			return
		}
		result, ok := groups.filePage(group, page)
		if !ok {
			http.Error(w, "Duplicate group unavailable", http.StatusNotFound)
			return
		}
		reply(w, result)
	default:
		http.Error(w, "Invalid view", http.StatusBadRequest)
	}
}

func (a *application) browseFolder(w http.ResponseWriter, r *http.Request) {
	var request struct{ Path string }
	if !decode(w, r, &request) {
		return
	}
	path := filepath.Clean(strings.TrimSpace(request.Path))
	if !localDirectory(path) {
		http.Error(w, "Choose an accessible local folder", http.StatusBadRequest)
		return
	}
	items, err := os.ReadDir(path)
	if err != nil {
		http.Error(w, "Folder unavailable", http.StatusForbidden)
		return
	}
	type folder struct {
		Name  string       `json:"name"`
		Path  string       `json:"path"`
		Alias *folderLabel `json:"alias,omitempty"`
	}
	result := struct {
		Path    string   `json:"path"`
		Parent  string   `json:"parent,omitempty"`
		Folders []folder `json:"folders"`
	}{Path: path, Folders: make([]folder, 0)}
	if parent := filepath.Dir(path); parent != path {
		result.Parent = parent
	}
	for _, item := range items {
		if item.IsDir() {
			child := folder{Name: item.Name(), Path: filepath.Join(path, item.Name())}
			for _, location := range a.folders {
				if samePath(child.Path, location.Path) {
					child.Alias = &location.folderLabel
					break
				}
			}
			result.Folders = append(result.Folders, child)
		}
	}
	reply(w, result)
}

func (a *application) open(w http.ResponseWriter, r *http.Request) {
	var request struct {
		ID        int
		Revision  uint64
		Duplicate bool
	}
	if !decode(w, r, &request) {
		return
	}
	a.mu.RLock()
	current, entries, groups := a.status, a.data, a.groups
	a.mu.RUnlock()
	if current.Revision != request.Revision || entries == nil {
		http.Error(w, "Results unavailable", http.StatusConflict)
		return
	}
	var path string
	if request.Duplicate && groups != nil && request.ID >= 0 && request.ID < len(groups.files) {
		path = filepath.Dir(groups.files[request.ID].Path)
	} else if !request.Duplicate {
		path = entries.directoryFor(request.ID)
	}
	if path == "" || !localDirectory(path) {
		http.Error(w, "Folder unavailable", http.StatusNotFound)
		return
	}
	inFront, err := openFolder(path)
	if err != nil {
		http.Error(w, "File manager unavailable", http.StatusInternalServerError)
		return
	}
	reply(w, map[string]bool{"inFront": inFront})
}

func engineErrorCode(err error) string {
	switch {
	case errors.Is(err, errTarget):
		return "target"
	case errors.Is(err, errEngineIntegrity):
		return "integrity"
	case errors.Is(err, errEngineMissing):
		return "missing"
	case errors.Is(err, errEngineBlocked):
		return "blocked"
	default:
		return "report"
	}
}
