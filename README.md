# Go URL Shortener

A small URL shortener with a Go backend and a React (Vite + TypeScript) frontend.

The backend exposes an API for creating short URLs and redirecting short IDs to their original long URLs. Short links are generated as `<base URL>/s/{shortID}`, where the base URL is `BASE_URL` in development and `DEPLOYED_URL` in production.

## Tech Stack

- **Backend:** Go (`net/http`), PostgreSQL (`database/sql` + `pgx`)
- **Frontend:** React, TypeScript, Vite, Tailwind CSS
- **Storage:** PostgreSQL (`url` table)

## Project Structure

```text
.
├── cmd/api/                 # API entrypoint and route registration
├── config/                  # Env loading and DB connection
├── internal/
│   ├── handler/             # HTTP handlers
│   ├── service/             # URL business logic
│   ├── repository/          # PostgreSQL queries
│   ├── shortid/             # Short ID generation / URL building
│   ├── response/            # JSON response helpers
│   ├── apperrors/           # App-level errors
│   └── model/               # Models
├── middleware/              # HTTP middleware (CORS preflight)
├── migrations/              # SQL migrations
├── tests/mocks/             # Test mocks
└── web/                     # React frontend
```

## Prerequisites

- Go (version from `go.mod`)
- Node.js + npm
- PostgreSQL

## Configuration

The backend reads environment variables (and loads `.env` if present):

```env
MODE=development
DATABASE_URL=postgres://user:password@localhost:5432/urlshortnerdb
BASE_URL=http://localhost:8080
DEPLOYED_URL=https://your-backend.onrender.com
LOG_LEVEL=INFO
ALLOWED_ORIGINS=http://localhost:5173
```

- `MODE` — `development` (default) uses `BASE_URL` for short links; `production` uses `DEPLOYED_URL`
- `DATABASE_URL` — PostgreSQL connection string
- `BASE_URL` — base URL used for short links in development (e.g. `http://localhost:8080/s/abc12345`)
- `DEPLOYED_URL` — base URL used for short links in production (e.g. `https://your-backend.onrender.com/s/abc12345`)
- `LOG_LEVEL` — optional; `DEBUG`, `INFO` (default), `WARN`, or `ERROR`. Application logs are emitted as JSON to stdout.
- `ALLOWED_ORIGINS` — comma-separated CORS origins; defaults to `*`
- `PORT` — optional; defaults to `8080` (Render injects this automatically)

## Database Setup

Create a PostgreSQL database, then apply the migration:

```bash
psql "$DATABASE_URL" -f migrations/000001_create_url_table.up.sql
```

The migration creates the `public.url` table with a unique `identifier`.

## Run the Backend

From the project root:

```bash
go run ./cmd/api
```

The API server starts on `http://localhost:8080`.

For live reload during development (optional, if you use Air):

```bash
air
```

## Run the Frontend

In a separate terminal:

```bash
cd web
npm install
npm run dev
```

The Vite dev server proxies API/short-link paths to the Go backend:

- `/url` -> `http://localhost:8080`
- `/s/` -> `http://localhost:8080`

This lets the frontend call the backend using relative URLs during development.

When deployed to Render with the frontend and backend as separate services, set `VITE_API_URL` on the Static Site to the backend origin (e.g. `https://your-backend.onrender.com`). Vite inlines it into the production bundle, so changing it requires a redeploy. Also set `ALLOWED_ORIGINS` on the backend to the frontend origin so the browser's CORS preflight is allowed.

## API

### Health check

`GET /`

Response:

```json
{
  "status": true,
  "msg": "alive",
  "data": null
}
```

### Create short URL

`POST /url`

Request body:

```json
{
  "long_url": "https://example.com/some/long/path"
}
```

Success response (`201`):

```json
{
  "status": true,
  "msg": "short url created",
  "data": {
    "short_url": "http://localhost:8080/s/abc12345"
  }
}
```

If the long URL already exists, the service returns the existing short URL.

### Redirect short URL

`GET /s/{shortID}`

- `302 Found` — redirects to the original long URL
- `404 Not Found` — when the short ID does not exist

## Testing

Run all Go tests:

```bash
go test ./...
```

Run a specific package:

```bash
go test ./internal/shortid
go test ./internal/service
go test ./internal/repository
go test ./internal/handler
```

Notes:

- `internal/repository` tests use `go-sqlmock`.
- `internal/service` and `internal/handler` tests use mocks from `tests/mocks`.
- Frontend lint/build (from `web/`):

```bash
npm run lint
npm run build
```

## How It Works (Dev)

1. The React app submits a long URL to `POST /url`.
2. The Vite dev server proxies `/url` to the Go API on `localhost:8080`.
3. The Go service generates (or reuses) a short identifier and stores the mapping in Postgres.
4. The API returns a short URL like `http://localhost:8080/s/{shortID}`.
5. Visiting `/s/{shortID}` is proxied to the Go API (in dev), which looks up the original URL and responds with an HTTP redirect.
