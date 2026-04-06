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
