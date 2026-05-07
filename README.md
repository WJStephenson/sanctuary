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

## Docker

Compose builds two images: the Go API (`api`) and nginx serving the production static UI (`web`). The UI proxies `/api` to the backend on the Docker network, so you use a **single published port** (default `8080` on the host) for the full app.

```bash
docker compose up --build
```

Open `http://127.0.0.1:8080`. API routes are also available on the same origin under `/api/...` (the browser only talks to nginx).

Application state (settings and managed bare repos) lives in the `sanctuary-data` volume at `/data` inside the API container. To **scan host folders** for adopted repositories, mount them into the API service and set the adopt path in the UI to the path *inside* the container, for example:

```yaml
services:
  api:
    volumes:
      - sanctuary-data:/data
      - /path/on/host/projects:/projects:ro
```

Then use adopt folder `/projects` in the web UI.

## Non-interactive Svelte CLI

To recreate the `web` app without prompts (for agents and CI), use the Svelte CLI with explicit options, for example:

`npx sv create web --template minimal --types ts --no-add-ons --install npm`
