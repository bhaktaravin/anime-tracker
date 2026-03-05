# Anime Tracker CLI

A command-line anime tracker built in Go, powered by the [Jikan API](https://jikan.moe) (MyAnimeList).

## Features

- **Search** anime by name via the Jikan/MAL API
- **Browse** top-rated anime
- **View details** for any anime (synopsis, genres, score, episodes)
- **Track** anime in a personal watchlist with statuses:
  - Plan to Watch / Watching / Completed / On Hold / Dropped
- **Score** anime with your personal rating (1-10)
- **Persist** your watchlist to disk (`~/.anime-tracker/watchlist.json`)

## Prerequisites

- [Go 1.21+](https://go.dev/dl/)

## Build & Run

```bash
go build -o anime-tracker.exe .
./anime-tracker.exe
```

Or run directly:

```bash
go run .
```

## Project Structure

```
anime-tracker/
├── main.go              # CLI interface and menu loop
├── jikan/
│   ├── client.go        # Jikan API HTTP client
│   └── models.go        # API response types
├── tracker/
│   └── watchlist.go     # Watchlist logic and persistence
├── go.mod
└── README.md
```

## Usage

```
╔══════════════════════════════════════╗
║        🎌 Anime Tracker CLI          ║
║     Powered by Jikan / MAL API       ║
╚══════════════════════════════════════╝

── Main Menu ──────────────────────────
  1. Search anime
  2. Top anime
  3. View watchlist
  4. Update anime status
  5. Remove from watchlist
  6. Anime details (by ID)
  7. Exit
───────────────────────────────────────
```

## API

This project uses the free [Jikan REST API v4](https://docs.api.jikan.moe/) — no API key required. Rate limit: ~3 requests/second.

## License

MIT
"# anime-tracker" 
