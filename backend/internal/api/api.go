package api

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"strconv"

	"github.com/sanctuary/sanctuary/backend/internal/adopter"
	"github.com/sanctuary/sanctuary/backend/internal/config"
	"github.com/sanctuary/sanctuary/backend/internal/gitops"
)

type Server struct {
	DataDir string
	Log     *slog.Logger
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/health", s.health)
	mux.HandleFunc("GET /api/v1/settings", s.getSettings)
	mux.HandleFunc("PUT /api/v1/settings", s.putSettings)
	mux.HandleFunc("POST /api/v1/adopt/scan", s.scan)
	mux.HandleFunc("POST /api/v1/repos/managed", s.initManaged)
	mux.HandleFunc("GET /api/v1/repos/commits", s.commits)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	cfg, err := config.Load(s.DataDir)
	if err != nil {
		s.logError("settings load", err)
		http.Error(w, "failed to load settings", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		AdoptRoot string `json:"adoptRoot"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if body.AdoptRoot != "" {
		if fi, err := os.Stat(body.AdoptRoot); err != nil || !fi.IsDir() {
			http.Error(w, "adoptRoot must be an existing directory", http.StatusBadRequest)
			return
		}
	}
	if err := config.Save(s.DataDir, config.Settings{AdoptRoot: body.AdoptRoot}); err != nil {
		s.logError("settings save", err)
		http.Error(w, "failed to save settings", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, config.Settings{AdoptRoot: body.AdoptRoot})
}

func (s *Server) scan(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Root string `json:"root"`
	}
	if r.Body != nil {
		dec := json.NewDecoder(r.Body)
		if err := dec.Decode(&body); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
	}
	root := body.Root
	if root == "" {
		cfg, err := config.Load(s.DataDir)
		if err != nil {
			s.logError("settings load", err)
			http.Error(w, "failed to load settings", http.StatusInternalServerError)
			return
		}
		root = cfg.AdoptRoot
	}
	if root == "" {
		http.Error(w, "root required (body.root or saved adoptRoot)", http.StatusBadRequest)
		return
	}
	repos, err := adopter.DiscoverGitRepos(root)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			http.Error(w, "path does not exist", http.StatusBadRequest)
			return
		}
		if errors.Is(err, fs.ErrInvalid) {
			http.Error(w, "not a directory", http.StatusBadRequest)
			return
		}
		s.logError("discover", err)
		http.Error(w, "scan failed", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"repos": repos})
}

func (s *Server) initManaged(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	path, err := gitops.InitBareRepo(s.DataDir, body.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"path": path})
}

func (s *Server) commits(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	repoPath := q.Get("path")
	if repoPath == "" {
		http.Error(w, "path query required", http.StatusBadRequest)
		return
	}
	limit := 100
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	commits, err := gitops.LogCommits(repoPath, limit)
	if err != nil {
		s.logError("commits", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"commits": commits})
}

func (s *Server) logError(msg string, err error) {
	if s.Log != nil {
		s.Log.Error(msg, "err", err)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
