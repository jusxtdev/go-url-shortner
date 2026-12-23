# Go URL Shortener

A small URL shortener with a Go backend and a React (Vite + TypeScript) frontend.

The backend exposes an API for creating short URLs and redirecting short IDs to their original long URLs. Short links are generated as `<base URL>/s/{shortID}`, where the base URL is `BASE_URL` in development and `DEPLOYED_URL` in production.

## Tech Stack

- **Backend:** Go (`net/http`), PostgreSQL (`database/sql` + `pgx/v5`), structured JSON logging (`log/slog`)
- **Frontend:** React, TypeScript, Vite, Tailwind CSS
- **Storage:** PostgreSQL (`url` table)
- **Hosting:** Render (Web Service + Static Site + Render Postgres)

## Project Structure

```text
.
├── cmd/api/                 # API entrypoint and route registration
├── config/                  # Env loading, DB connection, JSON logger
├── internal/
│   ├── handler/             # HTTP handlers
│   ├── service/             # URL business logic
│   ├── repository/          # PostgreSQL queries
│   ├── shortid/             # Short ID generation / URL building
│   ├── response/            # JSON response helpers
│   ├── apperrors/           # App-level errors
│   └── model/               # Models
├── middleware/              # CORS / OPTIONS preflight middleware
├── migrations/              # SQL migrations
├── tests/mocks/             # Test mocks
└── web/                     # React frontend
```

## Prerequisites

- Go (version from `go.mod`)
- Node.js + npm (Vite 8 requires Node 20.19+ or 22.12+; Render's default Node 24 works)
- PostgreSQL

## Configuration

The backend reads environment variables and loads `.env` if present. `.env` is gitignored.

### Backend

```env
MODE=development
PORT=8080
DATABASE_URL=postgres://user:password@localhost:5432/urlshortnerdb
BASE_URL=http://localhost:8080
DEPLOYED_URL=https://your-backend.onrender.com
LOG_LEVEL=INFO
ALLOWED_ORIGINS=http://localhost:5173
```

| Variable | Description |
|---|---|
| `MODE` | `development` (default) uses `BASE_URL` for short links; `production` uses `DEPLOYED_URL` |
| `PORT` | Optional; defaults to `8080`. Render injects this automatically. |
| `DATABASE_URL` | PostgreSQL connection string |
| `BASE_URL` | Base URL for short links in development, e.g. `http://localhost:8080/s/abc12345` |
| `DEPLOYED_URL` | Base URL for short links in production, e.g. `https://your-backend.onrender.com/s/abc12345` |
| `LOG_LEVEL` | Optional; `DEBUG`, `INFO` (default), `WARN`, or `ERROR` (`WARNING` also accepted) |
| `ALLOWED_ORIGINS` | Comma-separated CORS origins; defaults to `*`. Must be exact origins (scheme + host, no trailing slash). |

### Frontend

```env
VITE_API_URL=https://your-backend.onrender.com
```

- **Local dev:** leave `VITE_API_URL` unset. The frontend calls relative `/url`, and Vite's dev server proxies it to `http://localhost:8080`.
- **Production:** set `VITE_API_URL` to the backend origin (no trailing slash, no `/url` suffix). Vite only exposes `VITE_*` variables, and inlines them at build time, so changing it requires a rebuild/redeploy.

## Database Setup

Create a PostgreSQL database, then apply the migration:

```bash
psql "$DATABASE_URL" -f migrations/000001_create_url_table.up.sql
```

The migration creates the `public.url` table with a unique `identifier`. Migrations are not run automatically by the app.

## Run Locally

### Backend

From the project root:

```bash
go run ./cmd/api
```

The API server starts on `http://localhost:8080` by default. For live reload (optional, with Air):

```bash
air
```

### Frontend

In a separate terminal:

```bash
cd web
npm install
npm run dev
```

The Vite dev server proxies API/short-link paths to the Go backend:

- `/url` -> `http://localhost:8080`
- `/s/` -> `http://localhost:8080`

This proxy exists only in `vite dev`, not in the production build.

## Logging

Application logging uses Go's `log/slog` with `slog.NewJSONHandler` writing JSON lines to `stdout` (see `config/logger.go`). A single `*slog.Logger` is created in `main` and injected into the DB connection, service, and handler — there is no global logger.

`LOG_LEVEL` sets the minimum severity; levels are cumulative:

| `LOG_LEVEL` | Emits |
|---|---|
| `DEBUG` | Everything, including lookup steps and expected not-found results |
| `INFO` (default) | Startup, DB connected, server starting, created/reused short URLs, shutdown |
| `WARN` | Validation failures (bad JSON, invalid URL, missing short ID) and errors |
| `ERROR` | Only failed operations (DB, ID generation, startup/listen/shutdown failures) |

Errors are logged once at the layer that has the operation context (the service for DB/ID failures, `main` for startup/shutdown), wrapped with `%w` to preserve context between layers, and not re-logged by the handler. For safety, long URLs, request bodies, headers, and secrets are never logged — a submitted URL may contain tokens in its query string.

**On Render:** open the backend Web Service → **Logs** tab to search or live-tail these JSON lines (e.g. search `"operation":"add_url"` or `"level":"ERROR"`). Deploy logs are under the *Deploys* tab. Log retention is 7 / 14 / 30 days depending on workspace plan (Hobby / Pro / Scale+). Render does not emit runtime logs for Static Sites.

## Deploying on Render

The frontend and backend are deployed as two separate services. Deploy in this order:

1. **Render Postgres** — create the database and note its *External Database URL* (for the migration) and *Internal Database URL* (for the backend service).
2. **Backend Web Service**
   - Root Directory: *(leave blank — repo root)*
   - Build Command: `go build -o app ./cmd/api`
   - Start Command: `./app`
   - Health Check Path: `/`
   - Environment: `MODE=production`, `DATABASE_URL` (internal URL), `DEPLOYED_URL=https://<your-backend>.onrender.com`, `LOG_LEVEL=INFO`, `ALLOWED_ORIGINS=https://<your-frontend>.onrender.com` (optional; omit for `*`). `PORT` is injected by Render.
3. **Run the migration** from your machine:
   ```bash
   psql "<External Database URL>" -f migrations/000001_create_url_table.up.sql
   ```
4. **Frontend Static Site**
   - Root Directory: `web`
   - Build Command: `npm ci && npm run build`
   - Publish Directory: `dist` (relative to root `web`)
   - Environment: `VITE_API_URL=https://<your-backend>.onrender.com`

### CORS and request flow in production

The frontend and backend have different origins, so the browser sends an `OPTIONS` preflight before `POST /url`. `middleware.OptionsMiddleware` answers preflight requests and sets the CORS headers when the request's `Origin` matches `ALLOWED_ORIGINS`:

```text
Browser (frontend.onrender.com)
  ├── OPTIONS https://backend.onrender.com/url   → 200 + Access-Control-Allow-* headers
  ├── POST    https://backend.onrender.com/url   → 201 + { "data": { "short_url": ... } }
  └── navigate to https://backend.onrender.com/s/{shortID} → 302 to long URL
```

Generated short links use `DEPLOYED_URL`, so `/s/{shortID}` resolves directly on the backend — no proxy or rewrite rules are needed. Use HTTPS for both `VITE_API_URL` and `DEPLOYED_URL` to avoid mixed-content blocking.

## API

### Health check

`GET /` — returns `200 OK`:

```json
{
  "status": true,
  "msg": "alive",
  "data": null
}
```

### CORS preflight

`OPTIONS /url` — returns `200 OK` with `Access-Control-Allow-Origin` (when the origin is allowed), `Access-Control-Allow-Methods`, and `Access-Control-Allow-Headers` set by `middleware/options.go`.

### Create short URL

`POST /url`

Request body:

```json
{
  "long_url": "https://example.com/some/long/path"
}
```

Success response (`201 Created`):

```json
{
  "status": true,
  "msg": "short url created",
  "data": {
    "short_url": "http://localhost:8080/s/abc12345"
  }
}
```

The host in `short_url` comes from `BASE_URL` or `DEPLOYED_URL` depending on `MODE`. If the long URL already exists, the service returns its existing short URL.

| Status | Meaning |
|---|---|
| `201` | Short URL created or existing one returned |
| `400` | Malformed JSON or invalid URL (only `http`/`https` with a host are accepted) |
| `405` | Method not allowed |
| `500` | Internal server error (logged as JSON on the backend) |

### Redirect short URL

`GET /s/{shortID}`

- `302 Found` — redirects to the original long URL
- `404 Not Found` — when the short ID does not exist
- `405` — method not allowed

## Testing

Run all Go checks:

```bash
go vet ./...
go test ./...
go build ./...
```

Run a specific package:

```bash
go test ./config
go test ./internal/shortid
go test ./internal/service
go test ./internal/repository
go test ./internal/handler
```

Notes:

- `config` tests cover `MODE`/`DEPLOYED_URL` selection and `LOG_LEVEL` parsing.
- `internal/repository` tests use `go-sqlmock`.
- `internal/service` and `internal/handler` tests use mocks from `tests/mocks`.

Frontend lint/build (from `web/`):

```bash
npm run lint
npm run build
```

## How It Works (Dev)

1. The React app submits a long URL to `POST /url`.
2. The Vite dev server proxies `/url` to the Go API on `localhost:8080` (same-origin from the browser's perspective, so no CORS preflight).
3. The Go service generates (or reuses) a short identifier and stores the mapping in Postgres.
4. The API returns a short URL like `http://localhost:8080/s/{shortID}`.
5. Visiting `/s/{shortID}` is proxied to the Go API (in dev), which looks up the original URL and responds with an HTTP redirect.
