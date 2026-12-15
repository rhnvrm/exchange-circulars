# Go Server Configuration

The server is configured via environment variables. Copy `.env.example` to `.env` and customize as needed.

## Environment Variables

### Server Settings

| Variable | Default | Description |
|----------|---------|-------------|
| `ADDR` | `:8080` | Server listen address (e.g., `:9999`, `localhost:3000`) |
| `BASE_URL` | `http://localhost:8080` | Base URL for RSS feeds and links |
| `CONTENT_DIR` | `./hugo-site/content` | Directory containing markdown circulars |

### Embedded search

`SEARCH_INDEX_DIR` defaults to `./app-data/search` locally and `/data/search` in the Docker image.
Give each server instance its own writable directory. See [search setup](search-setup.md).

## Quick start

```bash
just serve
# Or choose another port
ADDR=:3000 BASE_URL=http://localhost:3000 go run ./cmd/server
```

## Production example

```bash
just build
export ADDR=:8080
export BASE_URL=https://example.com
export CONTENT_DIR=/data/content
export SEARCH_INDEX_DIR=/data/search
./server.bin
```
