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
