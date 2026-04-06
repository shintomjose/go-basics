# Todo REST API — Design Spec

## Overview

A Todo list application with a Go REST API backend and a vanilla HTML/CSS/JS frontend, all served from a single Go binary. Designed for local development and learning Go basics.

## Architecture

Single Go binary serves both the API and static frontend files.

```
go-basics/
├── main.go              # Entry point, router setup, starts server
├── handlers.go          # HTTP handler functions for todo CRUD
├── models.go            # Todo struct + in-memory store
├── static/
│   ├── index.html       # Single-page frontend
│   ├── style.css        # Styling
│   └── app.js           # Frontend logic (fetch API calls)
├── go.mod
└── README.md
```

**Run command:** `go run .` starts the server on `localhost:8080`.

## Tech Choices

- **Go standard library only** (`net/http`) — no external dependencies
- **Go 1.22+ routing** with method-based patterns (`GET /api/todos`, `POST /api/todos`)
- **In-memory storage** (`map[int]Todo` + `sync.Mutex`) — data resets on restart
- **Vanilla HTML/CSS/JS frontend** — no build tools, no Node.js required

## API Design

Base path: `/api/todos`

| Method | Endpoint           | Description     | Request Body    | Response            |
|--------|--------------------|-----------------|-----------------|---------------------|
| GET    | `/api/todos`       | List all todos  | —               | `[{id, title, done}]` |
| POST   | `/api/todos`       | Create a todo   | `{title}`       | `{id, title, done}` (201) |
| PUT    | `/api/todos/{id}`  | Update a todo   | `{title, done}` | `{id, title, done}` |
| DELETE | `/api/todos/{id}`  | Delete a todo   | —               | 204 No Content      |

### Error responses

- `400 Bad Request` — missing/invalid title on create, invalid JSON
- `404 Not Found` — todo ID doesn't exist
- `405 Method Not Allowed` — wrong HTTP method

All responses use `Content-Type: application/json` (except 204).

## Data Model

```go
type Todo struct {
    ID    int    `json:"id"`
    Title string `json:"title"`
    Done  bool   `json:"done"`
}
```

Storage: `map[int]Todo` with auto-incrementing integer ID, protected by `sync.Mutex` for concurrent access safety.

## Frontend

Single-page app using vanilla JavaScript `fetch()`:

- **Header** with app title
- **Input bar** — text field + "Add" button to create todos
- **Todo list** — each item shows:
  - Checkbox to toggle done/not done (PUT request)
  - Title text (strikethrough when done)
  - Delete button (DELETE request)
- **Empty state** — friendly message when no todos exist

All interactions are async via fetch — no page reloads.

## Routing

- `GET /` and non-`/api` paths → `http.FileServer` serves `static/` directory
- `/api/todos` and `/api/todos/{id}` → handler functions in `handlers.go`
