# Groupie Tracker

A minimal Go web app that consumes the Groupie Trackers public API and presents artist data via a simple website. Includes an example client-triggered event that calls the server to fetch a random artist.

## Features
- Fetches and caches API data (artists, locations, dates, relation) using only Go standard library
- HTTP endpoints:
  - `GET /` homepage listing artists
  - `GET /api/artists/{id}
- Frontend UI with a “Surprise me” button to trigger the event
- Basic unit tests for API client and server handlers

## Run
```bash
# from repo root
go run .
# open http://localhost:8080 (or set PORT=8090)
```

## Test
```bash
go test ./...
```

## Project Layout
- `cmd/server`: entrypoint
- `internal/api`: API client, models, in-memory cache
- `internal/server`: HTTP server, handlers, templates loader
- `web/templates`: HTML templates
- `web/static`: CSS/JS assets

## Notes
- Only the Go standard library is used
- The cache refreshes automatically every 5 minutes on access
- Error cases are surfaced with proper HTTP status codes and a friendly error page

 ## Author

niskakova & azhagpar & aospanova
