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
