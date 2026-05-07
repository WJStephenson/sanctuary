# Sanctuary — agent reference

Use this document when discussing or implementing Sanctuary so scope and terminology stay aligned with the product brief.

## Product

**Sanctuary** — A private, secure, self-hostable Git forge for personal sovereignty.

### Executive summary

Lightweight Git management for individual developers. No social noise (stars, followers, public feeds). Emphasises data ownership, redundant backups, and local-first management. Targets low-resource hardware (Raspberry Pi, VPS, NAS) with professional tooling: version control, issue tracking, multi-cloud disaster recovery.

### Architecture and philosophy

- **Zero social features:** No public profiles, explore page, or social networking.
- **Single-binary / Docker-first:** Deploy via `docker-compose` or a Go single binary plus static UI (nginx in Compose).
- **Database:** SQLite (`sanctuary.db`) with WAL enabled by default; PostgreSQL remains optional for larger deployments not yet wired.
- **Security:** Optional API token via `SANCTUARY_TOKEN`; secrets for S3-compatible providers encrypted at rest using `SANCTUARY_SECRET` or `SANCTUARY_MASTER_KEY`; SSH-key Git access and client-side encryption for outbound backups remain documented goals.

### Recommended stack

- **Backend:** Go (`net/http`, `go-git`, `modernc.org/sqlite`, MinIO client for S3-compatible APIs).
- **Frontend:** SvelteKit (static SPA build behind nginx in Docker).
- **Git engine:** Smart HTTP / internal SSH — **not implemented in tree yet**; PAT CRUD exists for future Git HTTP auth.
- **Backup engine:** Encrypted tarball of the data directory uploaded via S3-compatible APIs; “full rclone” breadth is future work.

### Phase 1 — Git server and UI (foundations)

**Repository management**

1. **Managed repositories:** Created in the UI; bare repos live under `<data>/repos/<name>.git` and are indexed in SQLite.
2. **Adopted repositories:** Scan paths on disk; paths are recorded in SQLite with `is_managed = 0`. Background indexer refreshes `HEAD` periodically.

**Git protocol**

- SSH / smart HTTP Git daemon: **planned** — no listener in this codebase yet.
- **Personal access tokens:** stored hashed (`san_*` prefix shown once on create); intended for future Git-over-HTTP auth.

**Web interface (implemented in this repo)**

- Commit history (existing route).
- File browser (tree + raw blob download).
- Commit graph data (parent links per commit for UI or future rendering).
- Issues and pull requests (personal workflow, SQLite-backed).

### Phase 2 — The “Guard” (backup and safety)

- **Multi-cloud mirroring:** S3-compatible providers stored in SQLite; upload uses MinIO client (AWS Signature V4).
- **Encrypted sync:** `gzip` tarball of the configured data directory, then AES-GCM using a passphrase supplied when triggering backup (not stored server-side).
- **Restore:** Download named object, decrypt, extract under `<data>/restore/<timestamp>/` by default (override with `extractDir` in API).
- **Atomic writes:** SQLite WAL + busy timeout; settings JSON uses rename-on-write. Further durability hardening optional.

### Advanced ideas (partial or proposed)

- **Time machine:** API aggregates commits on a calendar day (UTC) across indexed repos.
- **Local AI:** Not implemented (optional future: Ollama HTTP).
- **Sanctuary Wiki:** Markdown files under `<data>/wiki/<slug>.md` with REST API.
- **Deep search:** `rg` JSON output when ripgrep is installed on the server host.

### Implementation notes for agents

- Environment: Go backend + SvelteKit static frontend.
- **Indexer:** `internal/indexer` rescans adopt root and managed repos on an interval (default 45s) plus manual **Re-index** / settings-triggered sync.
- **Schema:** SQLite tables for repositories (`is_managed`), issues, pull_requests, access_tokens, storage_providers, backup_jobs.

### Success criteria (progress)

- UI remains structured for many repositories (indexed list + navigation).
- Portability: copying `/data` moves SQLite, wiki, managed bare repos, and JSON settings.
- Reliability: indexer updates heads periodically; backup jobs queue within the API (upload latency depends on network and tarball size).

## This repository — implemented scope

**Backend (`backend/cmd/sanctuary`)**

- SQLite store with migrations; WAL pragmas on open.
- REST API under `/api/v1`: settings, adopt scan (persists discovered repos), managed bare init, commits, repositories CRUD, indexer reindex, browse tree/blob/graph, issues, pulls, PATs, Guard providers/jobs/backup/restore, search, timemachine, wiki.
- Optional `SANCTUARY_TOKEN` bearer / `?token=` gate for `/api/*`.
- Background indexer goroutine.

**Frontend (`web/`)**

- Static adapter + SPA fallback for Docker/nginx.
- Pages: Home (adopt + scan), Repositories, Browse, Graph, Issues, Pull requests, Guard, Search, Time machine, Wiki, Commit history (`/repo`).

**Docker**

- `docker-compose.yml`: `api` + `web` (nginx proxy `/api` → Go).

**Deliberately out of scope here**

- Native Git smart HTTP / SSH server, git-lfs protocol, full rclone breadth, PostgreSQL switch, Ollama integration.
