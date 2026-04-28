import { useEffect, useState } from "react";
import "./App.css";

const API = "http://localhost:4000/api/todos";

export default function App() {
  const [todos, setTodos] = useState([]);
  const [title, setTitle] = useState("");
  const [loading, setLoading] = useState(false);
  const [editingId, setEditingId] = useState(null);
  const [editingTitle, setEditingTitle] = useState("");

  async function loadTodos() {
    setLoading(true);
    const res = await fetch(API);
    const data = await res.json();
    setTodos(data);
    setLoading(false);
  }

  async function addTodo(e) {
    e.preventDefault();
    if (!title.trim()) return;

    await fetch(API, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ title }),
    });

    setTitle("");
    loadTodos();
  }

  async function toggleTodo(todo) {
    await fetch(`${API}/${todo.id}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ title: todo.title, done: !todo.done }),
    });
    loadTodos();
  }

  async function deleteTodo(id) {
    await fetch(`${API}/${id}`, { method: "DELETE" });
    loadTodos();
  }

  function startEdit(todo) {
    setEditingId(todo.id);
    setEditingTitle(todo.title);
  }

  function cancelEdit() {
    setEditingId(null);
    setEditingTitle("");
  }

  async function updateTodo(todo) {
    const nextTitle = editingTitle.trim();
    if (!nextTitle) return;

    await fetch(`${API}/${todo.id}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ title: nextTitle, done: todo.done }),
    });

    cancelEdit();
    loadTodos();
  }

  useEffect(() => {
    loadTodos();
  }, []);

  function formatDate(value) {
    if (!value) return "";
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return "";
    return date.toLocaleString();
  }

  return (
    <div className="page">
      <section className="panel">
        <form onSubmit={addTodo} className="composer">
          <div className="composer-input">
            <label htmlFor="todo-title">New task</label>
            <input
              id="todo-title"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="Ship the CRUD demo, polish UI, write notes"
            />
          </div>
          <button className="btn primary" type="submit">
            Add task
          </button>
        </form>

        <div className="list-header">
          <h2 className="section-title">Tasks</h2>
          <span className="pill">{loading ? "Loading..." : "Live"}</span>
        </div>

        <ul className="todo-list">
          {todos.map((t) => (
            <li key={t.id} className={t.done ? "todo done" : "todo"}>
              <button
                className={t.done ? "check active" : "check"}
                onClick={() => toggleTodo(t)}
                type="button"
                aria-label={t.done ? "Mark as not done" : "Mark as done"}
              >
                {t.done ? "Done" : "Open"}
              </button>
              <div className="todo-main">
                {editingId === t.id ? (
                  <div className="edit-row">
                    <input
                      className="edit-input"
                      value={editingTitle}
                      onChange={(e) => setEditingTitle(e.target.value)}
                    />
                  </div>
                ) : (
                  <p className="todo-title">{t.title}</p>
                )}
                <p className="todo-meta">{formatDate(t.created_at)}</p>
              </div>
              <div className="todo-actions">
                {editingId === t.id ? (
                  <>
                    <button
                      className="btn primary"
                      type="button"
                      onClick={() => updateTodo(t)}
                    >
                      Update
                    </button>
                    <button
                      className="btn ghost"
                      type="button"
                      onClick={cancelEdit}
                    >
                      Cancel
                    </button>
                  </>
                ) : (
                  <>
                    <button
                      className="btn ghost"
                      type="button"
                      onClick={() => startEdit(t)}
                    >
                      Edit
                    </button>
                    <button
                      className="btn ghost"
                      type="button"
                      onClick={() => toggleTodo(t)}
                    >
                      Toggle
                    </button>
                  </>
                )}
                <button
                  className="btn danger"
                  type="button"
                  onClick={() => deleteTodo(t.id)}
                >
                  Delete
                </button>
              </div>
            </li>
          ))}
        </ul>

        {todos.length === 0 && !loading && (
          <div className="empty">
            <p>No tasks yet. Add your first one above.</p>
          </div>
        )}
      </section>
    </div>
  );
}