# OpenList Share Portal

[简体中文](README.zh-CN.md)

OpenList Share Portal is a standalone external portal for [OpenList](https://github.com/OpenListTeam/OpenList). It adds a clean public-facing layer for file sharing, collection uploads, and lightweight admin management while keeping your full OpenList interface private.

![OpenList Share Portal](docs/images/cover.png)

## Features

- **External share pages**: create public links for a directory or selected files.
- **Access controls**: optional password, expiration time, enable/disable switch, and visit-count limits.
- **Batch download**: visitors can select multiple files and download them as a ZIP package.
- **Collection forms**: create upload links for external users to submit files or folders.
- **Custom collection fields**: collect names, teams, notes, IDs, or any fields you configure.
- **Admin dashboard**: manage share links, collection links, submissions, and link status in one UI.
- **OpenList API based**: uses OpenList for storage and file operations; stores only portal metadata in SQLite.
- **Simple deployment**: one small Go binary with an embedded React SPA, published as a Docker image.

## Screenshots

### Admin Dashboard

![Admin dashboard](docs/images/admin-dashboard.png)

### Share Page

![Share page](docs/images/share-page.png)

### Collection Form

![Collection form](docs/images/collect-form.png)

## Docker Image

The image is available on Docker Hub:

```bash
docker pull introlqwq/openlist-share-portal:latest
```

Image pushed:

```text
docker.io/introlqwq/openlist-share-portal:latest
digest: sha256:00c93bc433f35cff7f60f13fdf18e9629134227b198a9aa077f2080aa7dead41
```

## Quick Deployment

If you already run OpenList with Docker Compose, add the `openlist-share-portal` service to the same Compose project and point `OPENLIST_URL` to the internal OpenList service name.

Example based on a standard OpenList Compose file:

```yaml
services:
  openlist:
    image: openlistteam/openlist:latest
    restart: unless-stopped
    volumes:
      - openlist-data:/opt/openlist/data
    ports:
      - "5244:5244"
    environment:
      - UMASK=022
      - TZ=Asia/Shanghai

  openlist-share-portal:
    image: introlqwq/openlist-share-portal:latest
    restart: unless-stopped
    depends_on:
      - openlist
    ports:
      - "5245:8080"
    environment:
      - OPENLIST_URL=http://openlist:5244
      - OPENLIST_PUBLIC_URL=http://localhost:5244
      - DB_PATH=/data/openlist-share-portal.db
      - PORT=8080
      - MAX_UPLOAD_SIZE=524288000
      - JWT_REFRESH_INTERVAL=24h
    volumes:
      - openlist-share-portal-data:/data

volumes:
  openlist-data:
  openlist-share-portal-data:
```

Start the stack:

```bash
docker compose up -d
```

Then open:

- OpenList: `http://localhost:5244`
- Share Portal admin: `http://localhost:5245/admin`

Use your OpenList admin username and password to sign in to the portal.

### Public URL Configuration

`OPENLIST_PUBLIC_URL` is used when rewriting download links for visitors. Set it to the URL that browsers can use to reach your OpenList instance.

For example:

```yaml
environment:
  - OPENLIST_URL=http://openlist:5244
  - OPENLIST_PUBLIC_URL=https://openlist.example.com
```

## Full Source Build

The repository also includes a source-build Compose file:

```bash
docker compose up --build
```

This starts both OpenList and OpenList Share Portal. OpenList is exposed on port `5244`; the portal is exposed on port `5245`.

## Architecture

```text
                         docker-compose network
┌───────────────────────────────────────────────────────────┐
│                                                           │
│  ┌─────────────────────┐      ┌────────────────────────┐  │
│  │      OpenList        │      │ OpenList Share Portal  │  │
│  │      :5244           │      │ :8080                  │  │
│  │                      │      │  ┌──────────────────┐  │  │
│  │  REST API            │◄─────┤  │ Go + Gin         │  │  │
│  │  /api/fs/list        │ JWT  │  │ SQLite metadata  │  │  │
│  │  /api/fs/get         │+sign │  ├──────────────────┤  │  │
│  │  /d/*path            │      │  │ React SPA        │  │  │
│  │  /p/*path            │      │  └──────────────────┘  │  │
│  └─────────────────────┘      └────────────────────────┘  │
└───────────────────────────────────────────────────────────┘
```

- **Go backend**: proxies OpenList API, manages sessions, validates share scopes, and stores portal metadata.
- **React SPA**: provides the admin dashboard, share file browser, and collection form UI.
- **SQLite**: stores share links, collection links, custom form fields, submissions, and admin session metadata.

## Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `OPENLIST_URL` | `http://localhost:5244` | Internal URL used by the portal to call the OpenList API. |
| `OPENLIST_PUBLIC_URL` | `http://localhost:5244` | Browser-facing OpenList URL used for download link rewriting. |
| `DB_PATH` | `ext-web.db` | SQLite database path. Use a mounted volume in Docker. |
| `PORT` | `8080` | HTTP listen port inside the container. |
| `MAX_UPLOAD_SIZE` | `524288000` | Maximum upload size in bytes. Default is 500 MB. |
| `JWT_REFRESH_INTERVAL` | `24h` | How often the portal refreshes the OpenList admin JWT. |
| `DEV_MODE` | `false` | Set to `true` to proxy the SPA to Vite during development. |

## Development

### Prerequisites

- Go 1.24+
- Node.js 20+

### Setup

```bash
# Frontend
cd web
npm install
npm run dev

# Backend, in another terminal
DEV_MODE=true go run main.go
```

The backend listens on `:8080` and proxies non-API requests to Vite in development mode.

### Build

```bash
cd web
npm run build

cd ..
go build -o ext-web .
```

### Test

```bash
go test ./...

cd web
npm run test
npm run test:coverage
```

## License

OpenList Share Portal is released under the MIT License. See [LICENSE](LICENSE).
