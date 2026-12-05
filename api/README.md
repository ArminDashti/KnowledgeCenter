# Knowledge Center API

Go (Gin) API that imports websites, scrapes them with per-host CSS profiles, and stores the
readable text as entries inside four sections: **History**, **Tech**, **Science**, and
**Engineering**. Data lives in a single SQLite file — no database server.

## Requirements

- Go 1.26+
- (optional) Docker, for the container image

## Configuration

Copy `.env.example` to `.env`:

```
SQLITE_PATH=data/knowledge.db
HTTP_ADDR=:8091
# CORS_ORIGINS=http://localhost:5173,http://127.0.0.1:4006
```

`SQLITE_PATH` is created on first start, including its parent directory. WAL mode, foreign
keys, and a 5s busy timeout are enabled by the driver DSN.

## Run

```powershell
go run ./cmd/server
```

Or with hot reload:

```powershell
air -c .air.toml
```

## Endpoints

| Method | Path | Notes |
| --- | --- | --- |
| GET | `/api/health` | Liveness |
| GET | `/api/topics` | Four sections with entry counts |
| GET | `/api/entries?category=&q=&limit=&offset=` | Grid data; `category` is optional |
| GET | `/api/entries/:id` | Full entry text and HTML |
| POST | `/api/entries` | Curated entry: `{ "title", "text", "category", "subcategory", "url" }` |
| POST | `/api/imports` | `{ "url": "...", "category": "history" }` |
| GET | `/api/imports` | Import jobs, newest first |
| GET | `/api/imports/:id` | Import plus its entries |
| DELETE | `/api/imports/:id` | Removes the import and its entries |
| GET/POST | `/api/scrape-profiles` | Per-host selectors |
| GET/PUT/DELETE | `/api/scrape-profiles/:id` | Per-host selectors |

Categories: `history`, `tech`, `science`, `engineering`. An import without a category
defaults to `tech`.

## Docker

```powershell
docker network create knowledge-center-net
docker compose up -d --build
```

The SQLite file is kept in the `knowledge_center_data` volume.

## Quiz, auth, and geography

The same database and API now also serve the CS quiz and the geography (flag + map) quiz.

Configuration adds:

```
JWT_SECRET=change-me-placeholder
INVITE_CODE=knowledge
ADMIN_EMAIL=admin@example.com
UPLOAD_DIR=uploads
```

Auth is a Bearer JWT; passwords are bcrypt hashed; signup requires the invite code
stored in `settings`. A user whose email matches `ADMIN_EMAIL` is promoted to admin.

| Method | Path | Notes |
| --- | --- | --- |
| POST | `/api/auth/register`, `/api/auth/login` | Returns `{ token, user }` |
| GET | `/api/auth/me` | Current user (auth) |
| PATCH | `/api/account` | Profile fields (auth) |
| POST | `/api/account/avatar`, `/api/account/password` | Auth |
| DELETE | `/api/account` | Auth |
| GET | `/api/profiles/:username` | Public profile with scores |
| GET | `/api/quizzes`, `/api/quizzes/:slug` | Public quiz metadata |
| GET | `/api/quizzes/:slug/play` | Questions without answers (auth) |
| POST | `/api/quizzes/:slug/submit` | Grades and stores a score (auth) |
| GET | `/api/geo/countries` | Country id/name/iso |
| GET | `/api/geo/countries/geojson` | Embedded FeatureCollection |
| GET | `/api/geo/countries/:id/neighbors` | Land neighbors |
| GET | `/api/scores?quiz_type=flag|map` | Public geography scoreboard |
| POST | `/api/scores` | Stores a geography score (auth) |
| GET/POST/PATCH/DELETE | `/api/admin/...` | Quiz and question CRUD, invite code (admin) |

`countries.geojson` ships inside the binary with `go:embed`; no runtime fetch.
Uploaded avatars are served from `UPLOAD_DIR` at `/uploads/`.
