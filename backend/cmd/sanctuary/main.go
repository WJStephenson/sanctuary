package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/sanctuary/sanctuary/backend/internal/api"
	"github.com/sanctuary/sanctuary/backend/internal/indexer"
	"github.com/sanctuary/sanctuary/backend/internal/store"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	dataDir := flag.String("data", "data", "application data directory")
	flag.Parse()
	if err := os.MkdirAll(*dataDir, 0o755); err != nil {
		slog.Error("data dir", "err", err)
		os.Exit(1)
	}
	st, err := store.Open(*dataDir)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	defer st.Close()

	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go indexer.Run(ctx, st, *dataDir, 45*time.Second, log)

	srv := &api.Server{DataDir: *dataDir, Store: st, Log: log}
	mux := http.NewServeMux()
	srv.Register(mux)
	h := cors(mux)
	if tok := os.Getenv("SANCTUARY_TOKEN"); tok != "" {
		h = api.RequireToken(tok, h)
	}
	log.Info("sanctuary", "addr", *addr, "data", *dataDir)
	if err := http.ListenAndServe(*addr, h); err != nil {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
