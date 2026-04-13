import { useEffect, useMemo, useState } from "react";

const apiBaseUrl = "http://localhost:8080";

async function readJSON(response) {
  const data = await response.json().catch(() => null);

  if (!response.ok) {
    throw new Error(data?.error || "Request failed.");
  }

  return data;
}

export default function App() {
  const [tasks, setTasks] = useState([]);
  const [title, setTitle] = useState("");
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  const stats = useMemo(() => {
    const completed = tasks.filter((task) => task.completed).length;
    return {
      total: tasks.length,
      completed,
      pending: tasks.length - completed,
    };
  }, [tasks]);

  const loadTasks = async () => {
    setLoading(true);
    setError("");

    try {
      const data = await readJSON(await fetch(`${apiBaseUrl}/tasks`));
      setTasks(data);
    } catch (err) {
      setError(err.message || "Failed to load tasks.");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadTasks();
  }, []);

  const handleSubmit = async (event) => {
    event.preventDefault();

    if (!title.trim()) {
      setError("Please enter a task title.");
      return;
    }

    setSubmitting(true);
    setError("");

    try {
      await readJSON(
        await fetch(`${apiBaseUrl}/tasks`, {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
          },
          body: JSON.stringify({ title: title.trim() }),
        }),
      );
      setTitle("");
      await loadTasks();
    } catch (err) {
      setError(err.message || "Failed to add task.");
    } finally {
      setSubmitting(false);
    }
  };

  const handleComplete = async (id) => {
    setError("");

    try {
      await readJSON(
        await fetch(`${apiBaseUrl}/tasks/${id}/complete`, {
          method: "PATCH",
        }),
      );
      await loadTasks();
    } catch (err) {
      setError(err.message || "Failed to complete task.");
    }
  };

  return (
    <div className="page-shell">
      <main className="app-card">
        <section className="hero-panel">
          <p className="eyebrow">React + Go API</p>
          <h1>Todo board backed by your Go server</h1>
          <p className="hero-copy">
            The frontend now talks to a simple JSON API, while your original
            gRPC server keeps running on the same shared in-memory task store.
          </p>

          <div className="stats-grid">
            <article className="stat-card">
              <span className="stat-label">Total tasks</span>
              <strong>{stats.total}</strong>
            </article>
            <article className="stat-card">
              <span className="stat-label">Completed</span>
              <strong>{stats.completed}</strong>
            </article>
            <article className="stat-card">
              <span className="stat-label">Pending</span>
              <strong>{stats.pending}</strong>
            </article>
          </div>
        </section>

        <section className="workspace-panel">
          <form className="task-form" onSubmit={handleSubmit}>
            <label className="field-label" htmlFor="title">
              New task
            </label>
            <div className="input-row">
              <input
                id="title"
                type="text"
                placeholder="Ship the React frontend"
                value={title}
                onChange={(event) => setTitle(event.target.value)}
              />
              <button type="submit" disabled={submitting}>
                {submitting ? "Saving..." : "Add task"}
              </button>
            </div>
          </form>

          <div className="toolbar">
            <h2>Task list</h2>
            <button className="ghost-button" type="button" onClick={loadTasks}>
              Refresh
            </button>
          </div>

          {error ? <p className="status-message error">{error}</p> : null}
          {loading ? <p className="status-message">Loading tasks...</p> : null}

          {!loading && tasks.length === 0 ? (
            <div className="empty-state">
              <h3>No tasks yet</h3>
              <p>Add your first item and it will appear here immediately.</p>
            </div>
          ) : null}

          {!loading && tasks.length > 0 ? (
            <ul className="task-list">
              {tasks.map((task) => (
                <li
                  key={task.id}
                  className={`task-item ${task.completed ? "is-complete" : ""}`}
                >
                  <div>
                    <p className="task-title">{task.title}</p>
                    <p className="task-meta">Task #{task.id}</p>
                  </div>

                  {task.completed ? (
                    <span className="task-badge">Done</span>
                  ) : (
                    <button
                      className="complete-button"
                      type="button"
                      onClick={() => handleComplete(task.id)}
                    >
                      Mark complete
                    </button>
                  )}
                </li>
              ))}
            </ul>
          ) : null}
        </section>
      </main>
    </div>
  );
}
