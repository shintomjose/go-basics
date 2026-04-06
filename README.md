# Go Todo REST API

A simple Todo list application with a Go REST API backend and vanilla HTML/CSS/JS frontend.

## Prerequisites

- [Go 1.22+](https://go.dev/dl/)

## Run

```bash
go run .
```

Open http://localhost:8080 in your browser.

## API

| Method | Endpoint           | Description    |
|--------|--------------------|----------------|
| GET    | `/api/todos`       | List all todos |
| POST   | `/api/todos`       | Create a todo  |
| PUT    | `/api/todos/{id}`  | Update a todo  |
| DELETE | `/api/todos/{id}`  | Delete a todo  |

## Test

```bash
go test -v ./...
```
