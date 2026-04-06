# Todo REST API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Todo CRUD REST API in Go with a vanilla HTML/CSS/JS frontend, all served from a single binary.

**Architecture:** Single Go binary using `net/http` (Go 1.22+ routing). In-memory storage with `sync.Mutex`. Static files served via `http.FileServer`. No external dependencies.

**Tech Stack:** Go 1.22+ standard library, vanilla HTML/CSS/JS

---

### Task 1: Install Go and Initialize Module

**Files:**
- Create: `go.mod`

- [ ] **Step 1: Install Go (if not already installed)**

Download and install Go 1.22+ from https://go.dev/dl/. On Windows, use the MSI installer. After installation, restart your terminal and verify:

```bash
go version
```

Expected: `go version go1.22.x` (or newer)

- [ ] **Step 2: Initialize Go module**

```bash
cd /c/Users/shintappan/Desktop/PROJECTS/go-basics
go mod init github.com/shintojose/go-basics
```

Expected: Creates `go.mod` with module path.

- [ ] **Step 3: Commit**

```bash
git add go.mod
git commit -m "chore: initialize Go module"
```

---

### Task 2: Create the Todo Model and In-Memory Store

**Files:**
- Create: `models.go`
- Test: `models_test.go`

- [ ] **Step 1: Write the test file for the store**

Create `models_test.go`:

```go
package main

import (
	"testing"
)

func TestAddTodo(t *testing.T) {
	store := NewStore()
	todo := store.Add("Buy groceries")

	if todo.ID != 1 {
		t.Errorf("expected ID 1, got %d", todo.ID)
	}
	if todo.Title != "Buy groceries" {
		t.Errorf("expected title 'Buy groceries', got '%s'", todo.Title)
	}
	if todo.Done != false {
		t.Error("expected Done to be false")
	}
}

func TestAddMultipleTodos(t *testing.T) {
	store := NewStore()
	store.Add("First")
	second := store.Add("Second")

	if second.ID != 2 {
		t.Errorf("expected ID 2, got %d", second.ID)
	}
}

func TestGetAllTodos(t *testing.T) {
	store := NewStore()
	store.Add("First")
	store.Add("Second")

	todos := store.GetAll()
	if len(todos) != 2 {
		t.Errorf("expected 2 todos, got %d", len(todos))
	}
}

func TestGetTodoByID(t *testing.T) {
	store := NewStore()
	store.Add("Test")

	todo, ok := store.GetByID(1)
	if !ok {
		t.Error("expected to find todo with ID 1")
	}
	if todo.Title != "Test" {
		t.Errorf("expected title 'Test', got '%s'", todo.Title)
	}

	_, ok = store.GetByID(999)
	if ok {
		t.Error("expected not to find todo with ID 999")
	}
}

func TestUpdateTodo(t *testing.T) {
	store := NewStore()
	store.Add("Original")

	updated, ok := store.Update(1, "Updated", true)
	if !ok {
		t.Error("expected update to succeed")
	}
	if updated.Title != "Updated" {
		t.Errorf("expected title 'Updated', got '%s'", updated.Title)
	}
	if updated.Done != true {
		t.Error("expected Done to be true")
	}

	_, ok = store.Update(999, "Nope", false)
	if ok {
		t.Error("expected update to fail for non-existent ID")
	}
}

func TestDeleteTodo(t *testing.T) {
	store := NewStore()
	store.Add("Delete me")

	ok := store.Delete(1)
	if !ok {
		t.Error("expected delete to succeed")
	}

	todos := store.GetAll()
	if len(todos) != 0 {
		t.Errorf("expected 0 todos after delete, got %d", len(todos))
	}

	ok = store.Delete(999)
	if ok {
		t.Error("expected delete to fail for non-existent ID")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test -v ./...
```

Expected: FAIL — `NewStore` and `Todo` are not defined.

- [ ] **Step 3: Write the model and store implementation**

Create `models.go`:

```go
package main

import "sync"

type Todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type Store struct {
	mu     sync.Mutex
	todos  map[int]Todo
	nextID int
}

func NewStore() *Store {
	return &Store{
		todos:  make(map[int]Todo),
		nextID: 1,
	}
}

func (s *Store) Add(title string) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo := Todo{
		ID:    s.nextID,
		Title: title,
		Done:  false,
	}
	s.todos[todo.ID] = todo
	s.nextID++
	return todo
}

func (s *Store) GetAll() []Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	todos := make([]Todo, 0, len(s.todos))
	for _, t := range s.todos {
		todos = append(todos, t)
	}
	return todos
}

func (s *Store) GetByID(id int) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo, ok := s.todos[id]
	return todo, ok
}

func (s *Store) Update(id int, title string, done bool) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.todos[id]
	if !ok {
		return Todo{}, false
	}

	todo := Todo{
		ID:    id,
		Title: title,
		Done:  done,
	}
	s.todos[id] = todo
	return todo, true
}

func (s *Store) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.todos[id]
	if !ok {
		return false
	}
	delete(s.todos, id)
	return true
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test -v ./...
```

Expected: All 6 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add models.go models_test.go
git commit -m "feat: add Todo model and in-memory store with tests"
```

---

### Task 3: Create HTTP Handlers

**Files:**
- Create: `handlers.go`
- Test: `handlers_test.go`

- [ ] **Step 1: Write the test file for handlers**

Create `handlers_test.go`:

```go
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func setupTestServer() (*Store, *http.ServeMux) {
	store := NewStore()
	mux := http.NewServeMux()
	registerRoutes(mux, store)
	return store, mux
}

func TestHandleListTodos_Empty(t *testing.T) {
	_, mux := setupTestServer()

	req := httptest.NewRequest(http.MethodGet, "/api/todos", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var todos []Todo
	json.NewDecoder(w.Body).Decode(&todos)
	if len(todos) != 0 {
		t.Errorf("expected 0 todos, got %d", len(todos))
	}
}

func TestHandleCreateTodo(t *testing.T) {
	_, mux := setupTestServer()

	body := bytes.NewBufferString(`{"title":"Test todo"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/todos", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", w.Code)
	}

	var todo Todo
	json.NewDecoder(w.Body).Decode(&todo)
	if todo.Title != "Test todo" {
		t.Errorf("expected title 'Test todo', got '%s'", todo.Title)
	}
	if todo.ID != 1 {
		t.Errorf("expected ID 1, got %d", todo.ID)
	}
}

func TestHandleCreateTodo_EmptyTitle(t *testing.T) {
	_, mux := setupTestServer()

	body := bytes.NewBufferString(`{"title":""}`)
	req := httptest.NewRequest(http.MethodPost, "/api/todos", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestHandleUpdateTodo(t *testing.T) {
	store, mux := setupTestServer()
	store.Add("Original")

	body := bytes.NewBufferString(`{"title":"Updated","done":true}`)
	req := httptest.NewRequest(http.MethodPut, "/api/todos/1", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var todo Todo
	json.NewDecoder(w.Body).Decode(&todo)
	if todo.Title != "Updated" {
		t.Errorf("expected title 'Updated', got '%s'", todo.Title)
	}
	if !todo.Done {
		t.Error("expected Done to be true")
	}
}

func TestHandleUpdateTodo_NotFound(t *testing.T) {
	_, mux := setupTestServer()

	body := bytes.NewBufferString(`{"title":"Nope","done":false}`)
	req := httptest.NewRequest(http.MethodPut, "/api/todos/999", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

func TestHandleDeleteTodo(t *testing.T) {
	store, mux := setupTestServer()
	store.Add("Delete me")

	req := httptest.NewRequest(http.MethodDelete, "/api/todos/1", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected status 204, got %d", w.Code)
	}
}

func TestHandleDeleteTodo_NotFound(t *testing.T) {
	_, mux := setupTestServer()

	req := httptest.NewRequest(http.MethodDelete, "/api/todos/999", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test -v ./...
```

Expected: FAIL — `registerRoutes` is not defined.

- [ ] **Step 3: Write the handlers implementation**

Create `handlers.go`:

```go
package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func registerRoutes(mux *http.ServeMux, store *Store) {
	mux.HandleFunc("GET /api/todos", handleListTodos(store))
	mux.HandleFunc("POST /api/todos", handleCreateTodo(store))
	mux.HandleFunc("PUT /api/todos/{id}", handleUpdateTodo(store))
	mux.HandleFunc("DELETE /api/todos/{id}", handleDeleteTodo(store))
}

func handleListTodos(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		todos := store.GetAll()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(todos)
	}
}

func handleCreateTodo(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Title string `json:"title"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
			return
		}
		if input.Title == "" {
			http.Error(w, `{"error":"title is required"}`, http.StatusBadRequest)
			return
		}

		todo := store.Add(input.Title)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(todo)
	}
}

func handleUpdateTodo(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
			return
		}

		var input struct {
			Title string `json:"title"`
			Done  bool   `json:"done"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
			return
		}

		todo, ok := store.Update(id, input.Title, input.Done)
		if !ok {
			http.Error(w, `{"error":"todo not found"}`, http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(todo)
	}
}

func handleDeleteTodo(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
			return
		}

		ok := store.Delete(id)
		if !ok {
			http.Error(w, `{"error":"todo not found"}`, http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test -v ./...
```

Expected: All tests PASS (model + handler tests).

- [ ] **Step 5: Commit**

```bash
git add handlers.go handlers_test.go
git commit -m "feat: add REST API handlers with tests"
```

---

### Task 4: Create Main Entry Point

**Files:**
- Create: `main.go`

- [ ] **Step 1: Write main.go**

Create `main.go`:

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	store := NewStore()
	mux := http.NewServeMux()

	// API routes
	registerRoutes(mux, store)

	// Static file server for frontend
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/", fs)

	fmt.Println("Server starting on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

- [ ] **Step 2: Verify it compiles**

```bash
go build -o /dev/null .
```

Expected: Compiles without errors.

- [ ] **Step 3: Commit**

```bash
git add main.go
git commit -m "feat: add main entry point with server and static file serving"
```

---

### Task 5: Create the Frontend

**Files:**
- Create: `static/index.html`
- Create: `static/style.css`
- Create: `static/app.js`

- [ ] **Step 1: Create static/index.html**

```html
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Go Todo App</title>
    <link rel="stylesheet" href="style.css">
</head>
<body>
    <div class="container">
        <h1>Todo List</h1>
        <form id="todo-form" class="todo-form">
            <input type="text" id="todo-input" placeholder="What needs to be done?" autocomplete="off">
            <button type="submit">Add</button>
        </form>
        <ul id="todo-list" class="todo-list"></ul>
        <p id="empty-state" class="empty-state">No todos yet. Add one above!</p>
    </div>
    <script src="app.js"></script>
</body>
</html>
```

- [ ] **Step 2: Create static/style.css**

```css
* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

body {
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    background: #f5f5f5;
    color: #333;
    line-height: 1.6;
}

.container {
    max-width: 600px;
    margin: 60px auto;
    padding: 0 20px;
}

h1 {
    text-align: center;
    margin-bottom: 30px;
    font-size: 2rem;
    color: #2d3436;
}

.todo-form {
    display: flex;
    gap: 10px;
    margin-bottom: 30px;
}

.todo-form input {
    flex: 1;
    padding: 12px 16px;
    border: 2px solid #ddd;
    border-radius: 8px;
    font-size: 1rem;
    outline: none;
    transition: border-color 0.2s;
}

.todo-form input:focus {
    border-color: #0984e3;
}

.todo-form button {
    padding: 12px 24px;
    background: #0984e3;
    color: white;
    border: none;
    border-radius: 8px;
    font-size: 1rem;
    cursor: pointer;
    transition: background 0.2s;
}

.todo-form button:hover {
    background: #0770c2;
}

.todo-list {
    list-style: none;
}

.todo-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 14px 16px;
    background: white;
    border-radius: 8px;
    margin-bottom: 8px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
    transition: box-shadow 0.2s;
}

.todo-item:hover {
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.12);
}

.todo-item input[type="checkbox"] {
    width: 20px;
    height: 20px;
    cursor: pointer;
    accent-color: #0984e3;
}

.todo-item .title {
    flex: 1;
    font-size: 1rem;
}

.todo-item.done .title {
    text-decoration: line-through;
    color: #b2bec3;
}

.todo-item .delete-btn {
    background: none;
    border: none;
    color: #d63031;
    font-size: 1.2rem;
    cursor: pointer;
    padding: 4px 8px;
    border-radius: 4px;
    opacity: 0.6;
    transition: opacity 0.2s;
}

.todo-item .delete-btn:hover {
    opacity: 1;
}

.empty-state {
    text-align: center;
    color: #b2bec3;
    font-size: 1.1rem;
    margin-top: 40px;
}
```

- [ ] **Step 3: Create static/app.js**

```javascript
const API = "/api/todos";
const todoList = document.getElementById("todo-list");
const todoForm = document.getElementById("todo-form");
const todoInput = document.getElementById("todo-input");
const emptyState = document.getElementById("empty-state");

async function fetchTodos() {
    const res = await fetch(API);
    const todos = await res.json();
    renderTodos(todos);
}

function renderTodos(todos) {
    todoList.innerHTML = "";
    emptyState.style.display = todos.length === 0 ? "block" : "none";

    todos.forEach(function (todo) {
        const li = document.createElement("li");
        li.className = "todo-item" + (todo.done ? " done" : "");

        const checkbox = document.createElement("input");
        checkbox.type = "checkbox";
        checkbox.checked = todo.done;
        checkbox.addEventListener("change", function () {
            toggleTodo(todo.id, todo.title, !todo.done);
        });

        const title = document.createElement("span");
        title.className = "title";
        title.textContent = todo.title;

        const deleteBtn = document.createElement("button");
        deleteBtn.className = "delete-btn";
        deleteBtn.textContent = "\u00D7";
        deleteBtn.title = "Delete";
        deleteBtn.addEventListener("click", function () {
            deleteTodo(todo.id);
        });

        li.appendChild(checkbox);
        li.appendChild(title);
        li.appendChild(deleteBtn);
        todoList.appendChild(li);
    });
}

todoForm.addEventListener("submit", async function (e) {
    e.preventDefault();
    const title = todoInput.value.trim();
    if (!title) return;

    await fetch(API, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ title: title }),
    });

    todoInput.value = "";
    fetchTodos();
});

async function toggleTodo(id, title, done) {
    await fetch(API + "/" + id, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ title: title, done: done }),
    });
    fetchTodos();
}

async function deleteTodo(id) {
    await fetch(API + "/" + id, {
        method: "DELETE",
    });
    fetchTodos();
}

// Load todos on page load
fetchTodos();
```

- [ ] **Step 4: Commit**

```bash
git add static/
git commit -m "feat: add frontend with HTML, CSS, and JS"
```

---

### Task 6: End-to-End Manual Test

- [ ] **Step 1: Start the server**

```bash
go run .
```

Expected: `Server starting on http://localhost:8080`

- [ ] **Step 2: Test in browser**

Open http://localhost:8080 in a browser. Verify:
1. Page loads with "Todo List" header and empty state message
2. Type a todo title and click "Add" — todo appears in the list
3. Click checkbox — todo gets strikethrough styling
4. Click × button — todo is deleted
5. Add multiple todos — all display correctly

- [ ] **Step 3: Test API with curl**

```bash
# Create a todo
curl -s -X POST http://localhost:8080/api/todos -H "Content-Type: application/json" -d '{"title":"Test from curl"}'

# List all todos
curl -s http://localhost:8080/api/todos

# Update a todo (use the ID from create response)
curl -s -X PUT http://localhost:8080/api/todos/1 -H "Content-Type: application/json" -d '{"title":"Updated","done":true}'

# Delete a todo
curl -s -X DELETE http://localhost:8080/api/todos/1
```

- [ ] **Step 4: Run all tests one final time**

```bash
go test -v ./...
```

Expected: All tests PASS.

- [ ] **Step 5: Final commit**

```bash
git add -A
git commit -m "chore: complete Todo REST API project"
```

---

### Task 7: Update README

**Files:**
- Modify: `README.md`

- [ ] **Step 1: Update README.md**

Replace contents of `README.md` with:

```markdown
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
```

- [ ] **Step 2: Commit**

```bash
git add README.md
git commit -m "docs: update README with usage instructions"
```
