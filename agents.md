# Sanctuary — agent reference

Use this document when discussing or implementing Sanctuary so scope and terminology stay aligned with the product brief.

## Product

**Sanctuary** — A private, secure, self-hostable Git forge for personal sovereignty.

### Executive summary

Lightweight Git management for individual developers. No social noise (stars, followers, public feeds). Emphasises data ownership, redundant backups, and local-first management. Targets low-resource hardware (Raspberry Pi, VPS, NAS) with professional tooling: version control, issue tracking, multi-cloud disaster recovery.

### Architecture and philosophy

- **Zero social features:** No public profiles, explore page, or social networking.
- **Single-binary / Docker-first:** Deploy via `docker-compose` or a Go (or Rust) binary.
- **Database:** SQLite by default; PostgreSQL optional for larger datasets.
- **Security:** Local-first auth, SSH-key Git access, client-side encryption for outbound cloud backups.

### Recommended stack

- **Backend:** Go (Git libraries, single binary).
- **Frontend:** SvelteKit or Tailwind CSS — fast, minimal UI.
- **Git engine:** Smart HTTP backend; internal SSH via `crypto/ssh`.
- **Backup engine:** Rclone-style integration for many storage providers.

### Phase 1 — Git server and UI (foundations)

**Repository management**

1. **Managed repositories:** Created in the UI; Sanctuary initialises and owns bare repos under internal `/data`.
2. **Adopted (linked) repositories:** “Scan & link” — user points Sanctuary at a folder of existing `.git` projects on the server; Sanctuary indexes without moving files.

**Git protocol (Phase 1 scope note)**

- SSH and HTTP Git access, PATs — planned; this phase may scaffold only where needed for UI.

**Web interface (roadmap)**

- File browser, commit graph, PRs and issues — iterative; Phase 1 focuses foundations + adopter + history.

### Phase 2 — The “Guard” (backup and safety)

- Multi-cloud mirroring (S3, GCS, Azure, S3-compatible).
- Encrypted sync before data leaves the server.
- One-click restore from cloud credentials + encryption key.
- Atomic writes for DB integrity under power loss.

### Advanced ideas (proposed)

- Time Machine: all projects’ state on a given date.
- Local AI (e.g. Ollama) for commit summaries and diff explanation.
- Sanctuary Wiki with Markdown and `[[backlinks]]` to code/issues.
- Deep search via ripgrep-like indexing.

### Implementation notes for agents

- Environment: Go backend + SvelteKit frontend.
- Git daemon: HTTP/SSH serving; include git-lfs support when implementing protocols.
- Indexer: background service watching adopted repos for changes and refreshing UI (real-time updates).
- Schema: SQLite for users, repositories (`is_managed`), issues, pull_requests, storage_providers.

### Success criteria

- UI stays responsive with 100+ repositories.
- Portability: moving `/data` moves app data.
- Reliability: push visible in UI quickly; cloud backup queued within ~60 seconds (when Phase 2 is present).

## This repository (Phase 1 current scope)

- Go API: adopt-path scanning (discover Git projects), optional managed bare init, commit history for a chosen repo path.
- SvelteKit UI: set/browse adopt root, list discovered repos, view commit history.
