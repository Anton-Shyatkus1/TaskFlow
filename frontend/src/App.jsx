import React, { useEffect, useMemo, useState } from 'react';

const API = '/api/tasks';

export default function App() {
  const [tasks, setTasks] = useState([]);
  const [filter, setFilter] = useState('all');
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [editing, setEditing] = useState(null);
  const [editTitle, setEditTitle] = useState('');
  const [editDescription, setEditDescription] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  async function request(url, options = {}) {
    const response = await fetch(url, {
      ...options,
      headers: { 'Content-Type': 'application/json', ...(options.headers || {}) }
    });
    if (!response.ok) {
      const message = await response.text();
      throw new Error(message || 'Не удалось выполнить запрос');
    }
    return response.status === 204 ? null : response.json();
  }

  async function loadTasks() {
    try {
      setError('');
      const data = await request(API);
      setTasks(data || []);
    } catch {
      setError('Не удалось подключиться к серверу. Убедитесь, что Go backend запущен.');
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { loadTasks(); }, []);

  async function addTask(event) {
    event.preventDefault();
    if (!title.trim()) return;
    try {
      const created = await request(API, {
        method: 'POST',
        body: JSON.stringify({ title, description })
      });
      setTasks(current => [...current, created]);
      setTitle('');
      setDescription('');
      setError('');
    } catch (e) { setError(e.message); }
  }

  async function toggleTask(task) {
    try {
      const updated = await request(`${API}/${task.id}`, {
        method: 'PUT',
        body: JSON.stringify({ ...task, done: !task.done })
      });
      setTasks(current => current.map(item => item.id === task.id ? updated : item));
    } catch (e) { setError(e.message); }
  }

  async function deleteTask(id) {
    try {
      await request(`${API}/${id}`, { method: 'DELETE' });
      setTasks(current => current.filter(task => task.id !== id));
    } catch (e) { setError(e.message); }
  }

  function beginEdit(task) {
    setEditing(task.id);
    setEditTitle(task.title);
    setEditDescription(task.description || '');
  }

  async function saveEdit(event) {
    event.preventDefault();
    const task = tasks.find(item => item.id === editing);
    if (!task || !editTitle.trim()) return;
    try {
      const updated = await request(`${API}/${editing}`, {
        method: 'PUT',
        body: JSON.stringify({ ...task, title: editTitle, description: editDescription })
      });
      setTasks(current => current.map(item => item.id === editing ? updated : item));
      setEditing(null);
    } catch (e) { setError(e.message); }
  }

  const visibleTasks = useMemo(() => tasks.filter(task => {
    if (filter === 'active') return !task.done;
    if (filter === 'done') return task.done;
    return true;
  }), [tasks, filter]);

  const completed = tasks.filter(task => task.done).length;
  const progress = tasks.length ? Math.round(completed / tasks.length * 100) : 0;

  return (
    <main className="page">
      <header className="topbar">
        <a className="brand" href="#"><span className="brand-mark">✓</span> taskflow</a>
        <span className="top-note">Пространство для ваших планов</span>
      </header>

      <section className="hero">
        <div>
          <p className="eyebrow">ВАШ ДЕНЬ ПОД КОНТРОЛЕМ</p>
          <h1>Меньше хаоса.<br /><span>Больше сделанного.</span></h1>
          <p className="hero-copy">Записывайте задачи, расставляйте приоритеты и двигайтесь к своим целям — шаг за шагом.</p>
        </div>
        <div className="progress-card">
          <div className="progress-top"><span>Общий прогресс</span><strong>{progress}%</strong></div>
          <div className="progress-track"><div className="progress-fill" style={{ width: `${progress}%` }} /></div>
          <div className="progress-bottom"><span>{completed} выполнено</span><span>{tasks.length} всего</span></div>
          <div className="progress-icon">✦</div>
        </div>
      </section>

      {error && <div className="error" role="alert">{error}</div>}

      <section className="workspace">
        <div className="section-heading">
          <div><p className="eyebrow">ПЛАНИРОВАНИЕ</p><h2>Мои задачи</h2></div>
          <span className="task-count">{tasks.length} задач</span>
        </div>

        <form className="add-card" onSubmit={addTask}>
          <div className="add-symbol">＋</div>
          <div className="form-fields">
            <input value={title} onChange={e => setTitle(e.target.value)} placeholder="Например, подготовить презентацию..." aria-label="Название новой задачи" maxLength="100" />
            <input className="description-input" value={description} onChange={e => setDescription(e.target.value)} placeholder="Добавить описание (необязательно)" aria-label="Описание новой задачи" maxLength="300" />
          </div>
          <button className="add-button" type="submit" disabled={!title.trim()}>Добавить задачу <span>↗</span></button>
        </form>

        <div className="list-toolbar">
          <div className="filters" role="group" aria-label="Фильтр задач">
            {[['all', 'Все'], ['active', 'Активные'], ['done', 'Выполненные']].map(([value, label]) =>
              <button key={value} className={filter === value ? 'filter active-filter' : 'filter'} onClick={() => setFilter(value)}>{label}</button>
            )}
          </div>
          <span className="subtle">{tasks.length - completed} осталось</span>
        </div>

        <div className="task-list">
          {loading ? <div className="empty">Загружаем задачи...</div> :
            visibleTasks.length === 0 ? (
              <div className="empty"><div className="empty-icon">✧</div><strong>Здесь пока пусто</strong><span>Добавьте задачу, чтобы начать свой список.</span></div>
            ) : visibleTasks.map(task => (
              <article className={`task-item ${task.done ? 'is-done' : ''}`} key={task.id}>
                {editing === task.id ? (
                  <form className="edit-form" onSubmit={saveEdit}>
                    <input value={editTitle} onChange={e => setEditTitle(e.target.value)} autoFocus maxLength="100" aria-label="Изменить название" />
                    <input value={editDescription} onChange={e => setEditDescription(e.target.value)} placeholder="Описание" maxLength="300" aria-label="Изменить описание" />
                    <div className="edit-actions"><button className="small-primary" type="submit">Сохранить</button><button className="small-quiet" type="button" onClick={() => setEditing(null)}>Отмена</button></div>
                  </form>
                ) : (
                  <>
                    <button className={`check ${task.done ? 'checked' : ''}`} onClick={() => toggleTask(task)} aria-label={task.done ? 'Вернуть в активные' : 'Отметить выполненной'}>{task.done ? '✓' : ''}</button>
                    <div className="task-content">
                      <h3>{task.title}</h3>
                      {task.description && <p>{task.description}</p>}
                    </div>
                    <span className={`status ${task.done ? 'status-done' : ''}`}>{task.done ? 'Готово' : 'В процессе'}</span>
                    <div className="task-actions">
                      <button onClick={() => beginEdit(task)} aria-label="Редактировать задачу" title="Редактировать">✎</button>
                      <button onClick={() => deleteTask(task.id)} aria-label="Удалить задачу" title="Удалить">×</button>
                    </div>
                  </>
                )}
              </article>
            ))}
        </div>
      </section>
      <footer><span>taskflow</span><span>Ваш фокус — ваш результат.</span></footer>
    </main>
  );
}
