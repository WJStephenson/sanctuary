package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/sanctuary/sanctuary/backend/internal/adopter"
	"github.com/sanctuary/sanctuary/backend/internal/backup"
	"github.com/sanctuary/sanctuary/backend/internal/config"
	"github.com/sanctuary/sanctuary/backend/internal/gitops"
	"github.com/sanctuary/sanctuary/backend/internal/indexer"
	"github.com/sanctuary/sanctuary/backend/internal/search"
	"github.com/sanctuary/sanctuary/backend/internal/store"
	"github.com/sanctuary/sanctuary/backend/internal/timemachine"
	"github.com/sanctuary/sanctuary/backend/internal/wiki"
)

type Server struct {
	DataDir string
	Store   *store.Store
	Log     *slog.Logger
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/health", s.health)
	mux.HandleFunc("GET /api/v1/settings", s.getSettings)
	mux.HandleFunc("PUT /api/v1/settings", s.putSettings)
	mux.HandleFunc("POST /api/v1/adopt/scan", s.scan)
	mux.HandleFunc("POST /api/v1/repos/managed", s.initManaged)
	mux.HandleFunc("GET /api/v1/repos/commits", s.commits)
	mux.HandleFunc("GET /api/v1/repositories", s.listRepositories)
	mux.HandleFunc("POST /api/v1/repositories", s.registerRepository)
	mux.HandleFunc("DELETE /api/v1/repositories/{id}", s.deleteRepository)
	mux.HandleFunc("POST /api/v1/indexer/reindex", s.reindexNow)
	mux.HandleFunc("GET /api/v1/browse/tree", s.browseTree)
	mux.HandleFunc("GET /api/v1/browse/blob", s.browseBlob)
	mux.HandleFunc("GET /api/v1/browse/graph", s.browseGraph)
	mux.HandleFunc("GET /api/v1/issues", s.listIssues)
	mux.HandleFunc("POST /api/v1/issues", s.createIssue)
	mux.HandleFunc("PATCH /api/v1/issues/{id}", s.patchIssue)
	mux.HandleFunc("GET /api/v1/pulls", s.listPulls)
	mux.HandleFunc("POST /api/v1/pulls", s.createPull)
	mux.HandleFunc("PATCH /api/v1/pulls/{id}", s.patchPull)
	mux.HandleFunc("GET /api/v1/tokens", s.listTokens)
	mux.HandleFunc("POST /api/v1/tokens", s.createToken)
	mux.HandleFunc("DELETE /api/v1/tokens/{id}", s.deleteToken)
	mux.HandleFunc("GET /api/v1/guard/providers", s.listProviders)
	mux.HandleFunc("POST /api/v1/guard/providers", s.createProvider)
	mux.HandleFunc("DELETE /api/v1/guard/providers/{id}", s.deleteProvider)
	mux.HandleFunc("POST /api/v1/guard/backup", s.triggerBackup)
	mux.HandleFunc("GET /api/v1/guard/jobs", s.listJobs)
	mux.HandleFunc("POST /api/v1/guard/restore", s.triggerRestore)
	mux.HandleFunc("GET /api/v1/search", s.doSearch)
	mux.HandleFunc("GET /api/v1/timemachine", s.doTimemachine)
	mux.HandleFunc("GET /api/v1/wiki", s.listWiki)
	mux.HandleFunc("GET /api/v1/wiki/{slug}", s.getWiki)
	mux.HandleFunc("PUT /api/v1/wiki/{slug}", s.putWiki)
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
	indexer.SyncOnce(s.Store, s.DataDir, s.Log)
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
	for _, rep := range repos {
		head := ""
		if h, err := gitops.HeadHash(rep.Path); err == nil {
			head = h
		}
		if _, err := s.Store.UpsertRepository(rep.Path, rep.Name, false, head); err != nil && s.Log != nil {
			s.Log.Warn("scan upsert", "path", rep.Path, "err", err)
		}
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
	head := ""
	if h, err := gitops.HeadHash(path); err == nil {
		head = h
	}
	if _, err := s.Store.UpsertRepository(path, body.Name, true, head); err != nil && s.Log != nil {
		s.Log.Warn("managed upsert", "err", err)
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

func (s *Server) listRepositories(w http.ResponseWriter, r *http.Request) {
	repos, err := s.Store.ListRepositories()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"repositories": repos})
}

func (s *Server) registerRepository(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path      string `json:"path"`
		Name      string `json:"name"`
		IsManaged bool   `json:"isManaged"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if body.Path == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}
	name := body.Name
	if name == "" {
		name = filepath.Base(body.Path)
	}
	head := ""
	if h, err := gitops.HeadHash(body.Path); err == nil {
		head = h
	}
	id, err := s.Store.UpsertRepository(body.Path, name, body.IsManaged, head)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (s *Server) deleteRepository(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if err := s.Store.DeleteRepository(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) reindexNow(w http.ResponseWriter, r *http.Request) {
	indexer.SyncOnce(s.Store, s.DataDir, s.Log)
	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) browseTree(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	path := q.Get("path")
	ref := q.Get("ref")
	if ref == "" {
		ref = "HEAD"
	}
	sub := q.Get("subpath")
	entries, err := gitops.ListTree(path, ref, sub)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

func (s *Server) browseBlob(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	path := q.Get("path")
	ref := q.Get("ref")
	file := q.Get("file")
	if ref == "" {
		ref = "HEAD"
	}
	if path == "" || file == "" {
		http.Error(w, "path and file required", http.StatusBadRequest)
		return
	}
	b, contentType, err := gitops.BlobContent(path, ref, file, 4<<20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b)
}

func (s *Server) browseGraph(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	path := q.Get("path")
	if path == "" {
		http.Error(w, "path required", http.StatusBadRequest)
		return
	}
	limit := 200
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	g, err := gitops.GraphCommits(path, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"commits": g})
}

func (s *Server) listIssues(w http.ResponseWriter, r *http.Request) {
	var repoID int64
	if v := r.URL.Query().Get("repoId"); v != "" {
		repoID, _ = strconv.ParseInt(v, 10, 64)
	}
	list, err := s.Store.ListIssues(repoID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"issues": list})
}

func (s *Server) createIssue(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RepoID int64  `json:"repoId"`
		Title  string `json:"title"`
		Body   string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if body.RepoID == 0 || body.Title == "" {
		http.Error(w, "repoId and title required", http.StatusBadRequest)
		return
	}
	id, err := s.Store.CreateIssue(body.RepoID, body.Title, body.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (s *Server) patchIssue(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	var body struct {
		Title  *string `json:"title"`
		Body   *string `json:"body"`
		Status *string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	title, bodyStr, status := "", "", ""
	if body.Title != nil {
		title = *body.Title
	}
	if body.Body != nil {
		bodyStr = *body.Body
	}
	if body.Status != nil {
		status = *body.Status
	}
	if err := s.Store.UpdateIssue(id, title, bodyStr, status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listPulls(w http.ResponseWriter, r *http.Request) {
	var repoID int64
	if v := r.URL.Query().Get("repoId"); v != "" {
		repoID, _ = strconv.ParseInt(v, 10, 64)
	}
	list, err := s.Store.ListPullRequests(repoID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pullRequests": list})
}

func (s *Server) createPull(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RepoID        int64  `json:"repoId"`
		Title         string `json:"title"`
		Body          string `json:"body"`
		SourceBranch  string `json:"sourceBranch"`
		TargetBranch  string `json:"targetBranch"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if body.RepoID == 0 || body.Title == "" {
		http.Error(w, "repoId and title required", http.StatusBadRequest)
		return
	}
	id, err := s.Store.CreatePullRequest(body.RepoID, body.Title, body.Body, body.SourceBranch, body.TargetBranch)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (s *Server) patchPull(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	var body struct {
		Title  *string `json:"title"`
		Body   *string `json:"body"`
		Status *string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	title, bodyStr, status := "", "", ""
	if body.Title != nil {
		title = *body.Title
	}
	if body.Body != nil {
		bodyStr = *body.Body
	}
	if body.Status != nil {
		status = *body.Status
	}
	if err := s.Store.UpdatePullRequest(id, title, bodyStr, status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listTokens(w http.ResponseWriter, r *http.Request) {
	toks, err := s.Store.ListAccessTokens()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tokens": toks})
}

func (s *Server) createToken(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Label     string  `json:"label"`
		ExpiresAt *string `json:"expiresAt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	var exp *time.Time
	if body.ExpiresAt != nil && *body.ExpiresAt != "" {
		t, err := time.Parse(time.RFC3339, *body.ExpiresAt)
		if err != nil {
			http.Error(w, "expiresAt must be RFC3339", http.StatusBadRequest)
			return
		}
		exp = &t
	}
	raw, id, err := s.Store.CreateAccessToken(body.Label, exp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "token": raw})
}

func (s *Server) deleteToken(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if err := s.Store.DeleteAccessToken(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listProviders(w http.ResponseWriter, r *http.Request) {
	list, err := s.Store.ListStorageProviders()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"providers": list})
}

func (s *Server) createProvider(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name            string `json:"name"`
		ProviderType    string `json:"providerType"`
		Endpoint        string `json:"endpoint"`
		Bucket          string `json:"bucket"`
		Region          string `json:"region"`
		AccessKeyID     string `json:"accessKeyId"`
		SecretAccessKey string `json:"secretAccessKey"`
		UseSSL          bool   `json:"useSsl"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if body.Name == "" || body.Endpoint == "" || body.Bucket == "" || body.AccessKeyID == "" || body.SecretAccessKey == "" {
		http.Error(w, "name, endpoint, bucket, accessKeyId, secretAccessKey required", http.StatusBadRequest)
		return
	}
	pt := body.ProviderType
	if pt == "" {
		pt = "s3"
	}
	id, err := s.Store.CreateStorageProvider(body.Name, pt, body.Endpoint, body.Bucket, body.Region, body.AccessKeyID, body.SecretAccessKey, body.UseSSL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (s *Server) deleteProvider(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	if err := s.Store.DeleteStorageProvider(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) triggerBackup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ProviderID int64  `json:"providerId"`
		Passphrase string `json:"passphrase"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if body.ProviderID == 0 || body.Passphrase == "" {
		http.Error(w, "providerId and passphrase required", http.StatusBadRequest)
		return
	}
	jobID, err := s.Store.CreateBackupJob(body.ProviderID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	backup.RunBackup(r.Context(), s.Store, s.DataDir, jobID, body.ProviderID, body.Passphrase)
	writeJSON(w, http.StatusAccepted, map[string]int64{"jobId": jobID})
}

func (s *Server) listJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := s.Store.ListBackupJobs(40)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"jobs": jobs})
}

func (s *Server) triggerRestore(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ProviderID int64  `json:"providerId"`
		ObjectKey  string `json:"objectKey"`
		Passphrase string `json:"passphrase"`
		ExtractDir string `json:"extractDir"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if body.ProviderID == 0 || body.ObjectKey == "" || body.Passphrase == "" {
		http.Error(w, "providerId, objectKey, passphrase required", http.StatusBadRequest)
		return
	}
	if err := backup.RunRestore(r.Context(), s.Store, s.DataDir, body.ProviderID, body.ObjectKey, body.Passphrase, body.ExtractDir); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "restored"})
}

func (s *Server) doSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	root := r.URL.Query().Get("root")
	if root == "" {
		cfg, _ := config.Load(s.DataDir)
		root = cfg.AdoptRoot
		if root == "" {
			root = s.DataDir
		}
	}
	matches, err := search.Ripgrep(r.Context(), root, q)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"matches": matches})
}

func (s *Server) doTimemachine(w http.ResponseWriter, r *http.Request) {
	day := r.URL.Query().Get("date")
	snap, err := timemachine.Snapshot(s.Store, day)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"snapshot": snap})
}

func (s *Server) listWiki(w http.ResponseWriter, r *http.Request) {
	pages, err := wiki.List(s.DataDir)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pages": pages})
}

func (s *Server) getWiki(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	b, err := wiki.Read(s.DataDir, slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"slug": slug, "markdown": string(b)})
}

func (s *Server) putWiki(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read body", http.StatusBadRequest)
		return
	}
	if err := wiki.Write(s.DataDir, slug, body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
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
