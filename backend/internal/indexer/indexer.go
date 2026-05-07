package indexer

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sanctuary/sanctuary/backend/internal/adopter"
	"github.com/sanctuary/sanctuary/backend/internal/config"
	"github.com/sanctuary/sanctuary/backend/internal/gitops"
	"github.com/sanctuary/sanctuary/backend/internal/store"
)

func SyncOnce(st *store.Store, dataDir string, log *slog.Logger) {
	runOnce(st, dataDir, log)
}

func Run(ctx context.Context, st *store.Store, dataDir string, interval time.Duration, log *slog.Logger) {
	if interval <= 0 {
		interval = 45 * time.Second
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	runOnce(st, dataDir, log)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			runOnce(st, dataDir, log)
		}
	}
}

func runOnce(st *store.Store, dataDir string, log *slog.Logger) {
	indexManaged(st, dataDir, log)
	cfg, err := config.Load(dataDir)
	if err != nil || cfg.AdoptRoot == "" {
		return
	}
	repos, err := adopter.DiscoverGitRepos(cfg.AdoptRoot)
	if err != nil {
		if log != nil {
			log.Warn("indexer adopt scan", "err", err)
		}
		return
	}
	for _, rep := range repos {
		head := ""
		if h, err := gitops.HeadHash(rep.Path); err == nil {
			head = h
		}
		if _, err := st.UpsertRepository(rep.Path, rep.Name, false, head); err != nil && log != nil {
			log.Warn("indexer upsert", "path", rep.Path, "err", err)
		}
	}
}

func indexManaged(st *store.Store, dataDir string, log *slog.Logger) {
	glob := filepath.Join(dataDir, "repos", "*.git")
	matches, err := filepath.Glob(glob)
	if err != nil {
		return
	}
	for _, p := range matches {
		fi, err := os.Stat(p)
		if err != nil || !fi.IsDir() {
			continue
		}
		base := filepath.Base(p)
		name := strings.TrimSuffix(base, ".git")
		head := ""
		if h, err := gitops.HeadHash(p); err == nil {
			head = h
		}
		if _, err := st.UpsertRepository(p, name, true, head); err != nil && log != nil {
			log.Warn("indexer managed upsert", "path", p, "err", err)
		}
	}
}
