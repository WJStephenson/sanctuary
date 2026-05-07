# Sanctuary

A private, self-hostable Git forge. See [agents.md](./agents.md) for the product brief and agent context.

## Phase 1 — local development

**Backend (Go):** initialises bare repositories, scans a folder for Git projects (adopted repos), and serves commit history over HTTP.

```bash
cd backend
go run ./cmd/sanctuary -addr 127.0.0.1:8080 -data ../data
```

**Frontend (SvelteKit):** configure the adopt folder, scan for repositories, open commit history.

```bash
cd web
npm run dev
```

The Vite dev server proxies `/api` to `http://127.0.0.1:8080`. Run the backend first, then open the app URL shown by Vite (usually `http://127.0.0.1:5173`).

## Non-interactive Svelte CLI

To recreate the `web` app without prompts (for agents and CI), use the Svelte CLI with explicit options, for example:

`npx sv create web --template minimal --types ts --no-add-ons --install npm`
