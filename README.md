# Sanctuary

A private, self-hostable Git forge. See [agents.md](./agents.md) for the full product brief and what this repository implements.

## Run locally

**API (Go):**

```bash
cd backend
go run ./cmd/sanctuary -addr 127.0.0.1:8080 -data ../data
```

Optional:

- `SANCTUARY_TOKEN` — if set, `/api/*` requires `Authorization: Bearer …` or `?token=`.
- `SANCTUARY_SECRET` or `SANCTUARY_MASTER_KEY` — encrypt S3 secret keys stored for Guard providers.

**Web (SvelteKit):**

```bash
cd web
npm install
npm run dev
```

Vite proxies `/api` to `http://127.0.0.1:8080`.

## Docker Compose

Build and run the API plus nginx (static UI on host port **8080**):

```bash
docker compose up --build
```

Open `http://127.0.0.1:8080`. To scan adopted repos that live on the host filesystem, mount directories into the **api** service and point the adopt folder at the in-container path (see [agents.md](./agents.md)).

Set `SANCTUARY_SECRET` (or use Compose `environment`) before storing cloud credentials in the UI.

## Non-interactive Svelte CLI

`npx sv create web --template minimal --types ts --no-add-ons --install npm`
