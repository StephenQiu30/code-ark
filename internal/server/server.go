package server

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"

	"github.com/StephenQiu30/code-ark/internal/catalog"
	"github.com/StephenQiu30/code-ark/internal/preflight"
	"github.com/StephenQiu30/code-ark/internal/runtime"
)

// NewHandler builds the HTTP handler for the Code Ark API and embedded Web console.
func NewHandler(mgr *runtime.Manager, webFS fs.FS) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "dataDir": mgr.DataDir})
	})

	mux.HandleFunc("GET /api/preflight", func(w http.ResponseWriter, r *http.Request) {
		var ports []int
		for _, s := range catalog.ListServices() {
			ports = append(ports, s.Ports...)
		}
		writeJSON(w, http.StatusOK, preflight.Check(r.Context(), ports))
	})

	mux.HandleFunc("GET /api/catalog", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"services": catalog.ListServices(),
			"scenes":   catalog.ListScenes(),
		})
	})

	mux.HandleFunc("GET /api/services", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"items": mgr.Status(r.Context()),
		})
	})

	mux.HandleFunc("POST /api/services/{id}/up", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		results, err := mgr.Up(r.Context(), []string{id}, true)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "probes": results})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "probes": results})
	})

	mux.HandleFunc("POST /api/services/{id}/stop", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := mgr.Stop(r.Context(), []string{id}); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	mux.HandleFunc("POST /api/services/{id}/down", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := mgr.Down(r.Context(), []string{id}); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	mux.HandleFunc("GET /api/services/{id}/logs", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		out, err := mgr.Logs(r.Context(), id, 120)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "logs": out})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"logs": out})
	})

	mux.HandleFunc("POST /api/scenes/{id}/up", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		results, err := mgr.Up(r.Context(), []string{id}, true)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "probes": results})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "probes": results})
	})

	if webFS != nil {
		fileServer := http.FileServer(http.FS(webFS))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				http.NotFound(w, r)
				return
			}
			clean := strings.TrimPrefix(r.URL.Path, "/")
			if clean != "" {
				if _, err := fs.Stat(webFS, clean); err == nil {
					fileServer.ServeHTTP(w, r)
					return
				}
			}
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			fileServer.ServeHTTP(w, r2)
		})
	}

	return mux
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
