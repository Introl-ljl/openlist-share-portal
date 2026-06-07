# OpenList External Web

A standalone external web interface for [OpenList](https://github.com/introl/OpenList) that provides file sharing, collection submission, and admin management atop the OpenList REST API.

## Quick Start

```bash
docker compose up
```

This starts both OpenList (port 5244) and ext-web (port 5245). The admin panel is available at `http://localhost:5245`.

## Architecture

```
                         docker-compose network
┌───────────────────────────────────────────────────────────┐
│                                                           │
│  ┌─────────────────────┐      ┌────────────────────────┐  │
│  │     OpenList         │      │       ext-web           │  │
│  │     :5244            │      │       :8080             │  │
│  │                      │      │  ┌──────────────────┐  │  │
│  │  REST API            │◄─────┤  │  Go (gin)        │  │  │
│  │  /api/fs/list        │ JWT  │  │  + SQLite         │  │  │
│  │  /api/fs/get         │+sign │  ├──────────────────┤  │  │
│  │  /d/*path            │      │  │  React SPA (built)│  │  │
│  │  /p/*path            │      │  └──────────────────┘  │  │
│  └─────────────────────┘      └────────────────────────┘  │
└───────────────────────────────────────────────────────────┘
```

- **Go backend** (gin): proxies OpenList API, manages sessions, stores share/collect metadata in SQLite
- **React SPA**: serves as both file browser and admin panel, built and embedded via `//go:embed`
- **SQLite**: lightweight metadata store for share links, collections, and admin sessions

## Environment Variables

| Variable               | Default                  | Description                                    |
|------------------------|--------------------------|------------------------------------------------|
| `OPENLIST_URL`         | `http://localhost:5244`  | Internal URL for the OpenList API              |
| `OPENLIST_PUBLIC_URL`  | `http://localhost:5244`  | Public URL for download link rewriting         |
| `DB_PATH`              | `ext-web.db`             | Path to SQLite database file                   |
| `PORT`                 | `8080`                   | HTTP listen port                               |
| `MAX_UPLOAD_SIZE`      | `524288000`              | Max upload size in bytes (500 MB)              |
| `JWT_REFRESH_INTERVAL` | `24h`                    | How often to refresh the admin JWT             |
| `DEV_MODE`             | `false`                  | Set to `true` to proxy SPA to Vite dev server  |

## Development

### Prerequisites

- Go 1.24+
- Node.js 20+

### Setup

```bash
# Frontend
cd web
npm install
npm run dev    # Vite dev server on :5173

# Backend (separate terminal)
DEV_MODE=true go run main.go    # Go on :8080, proxies non-API to :5173
```

### Building

```bash
# Build frontend
cd web && npm run build

# Build backend (embeds web/dist)
cd .. && go build -o ext-web .
```

### Testing

```bash
# Backend
go test ./...

# Frontend
cd web
npm run test
npm run test:coverage
```

## License

OpenList External Web is released under the MIT License. See [LICENSE](LICENSE).
