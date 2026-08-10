package api

import (
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/rs/cors"
	"github.com/trithemius/parq/internal/config"
	"github.com/trithemius/parq/internal/store"
)

type Server struct {
	store     *store.MultiStore
	cfg       *config.Config // single config for backward compat (first/default parquet)
	multiCfg  *config.MultiConfig
	staticFS  fs.FS
	basePath  string
}

// NewRouter configures the HTTP router. staticFS is the filesystem used to
// serve frontend assets; pass the embedded web.Dist for a self-contained
// binary, or os.DirFS(dir) to serve from disk during development.
func NewRouter(ms *store.MultiStore, mc *config.MultiConfig, staticFS fs.FS, corsOrigins, basePath string) http.Handler {
	srv := &Server{
		store:    ms,
		multiCfg: mc,
		staticFS: staticFS,
		basePath: basePath,
	}

	// Set default config to first parquet (for backward compat)
	if len(mc.Parquets) > 0 {
		if cfg, err := mc.Parquets[0].Resolve(); err == nil {
			srv.cfg = cfg
		}
	}

	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("GET /api/schema", srv.handleGetSchema)
	mux.HandleFunc("GET /api/meta", srv.handleGetMeta)
	mux.HandleFunc("GET /api/stats", srv.handleGetStats)
	mux.HandleFunc("GET /api/rows", srv.handleGetRows)
	mux.HandleFunc("GET /api/rows/{idx}", srv.handleGetRow)
	mux.HandleFunc("PUT /api/rows/{idx}", srv.handleUpdateRow)
	mux.HandleFunc("DELETE /api/rows/{idx}", srv.handleDeleteRow)
	mux.HandleFunc("GET /api/subdirs", srv.handleGetSubdirs)
	mux.HandleFunc("GET /api/thumbnail", srv.handleGetThumbnail)
	mux.HandleFunc("GET /api/file", srv.handleGetFile)
	mux.HandleFunc("GET /api/rows/{idx}/download", srv.handleDownload)
	mux.HandleFunc("POST /api/discover", srv.handleDiscover)
	mux.HandleFunc("GET /api/parquets", srv.handleGetParquets)

	// Static files
	mux.HandleFunc("/", srv.handleStatic)

	c := cors.New(cors.Options{
		AllowedOrigins: []string{corsOrigins},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization"},
	})

	return c.Handler(mux)
}

// getStoreAndConfig extracts the store and config for a given parquet name
func (s *Server) getStoreAndConfig(name string) (*store.MemoryStore, *config.Config, error) {
	store, err := s.store.StoreFor(name)
	if err != nil {
		return nil, nil, err
	}
	cfg, err := s.store.GetConfig(name)
	if err != nil {
		return nil, nil, err
	}
	return store, cfg, nil
}

func (s *Server) handleGetSchema(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("parquet")
	if name == "" {
		// Return first/default config
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.cfg)
		return
	}

	cfg, err := s.store.GetConfig(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cfg)
}

func (s *Server) handleGetMeta(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("parquet")
	if name == "" {
		name = s.store.StoreNames()[0]
	}

	store, err := s.store.StoreFor(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	cfg, err := s.store.GetConfig(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	stats, _ := store.Stats()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"status": "ok",
		"stats":  stats,
		"config": cfg,
	})
}

func (s *Server) handleGetParquets(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"parquets": s.store.StoreNames(),
	})
}

// handleStatic serves embedded frontend assets with SPA fallback: any path
// that does not resolve to a real file falls back to index.html so that
// client-side routes work on refresh.
func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if p == "" || p == "." {
		p = "index.html"
	}

	if _, err := fs.Stat(s.staticFS, p); err != nil {
		// Unknown path -> serve index.html directly (no redirect) so that
		// SPA deep links resolve without changing the browser URL.
		serveIndex(w, r, s.staticFS)
		return
	}

	http.FileServerFS(s.staticFS).ServeHTTP(w, r)
}

// serveIndex writes index.html from the static FS without invoking the
// file-server redirect that canonicalizes /index.html to /.
func serveIndex(w http.ResponseWriter, r *http.Request, fsys fs.FS) {
	f, err := fsys.Open("index.html")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeContent(w, r, "index.html", stat.ModTime(), f.(io.ReadSeeker))
}
