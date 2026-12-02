package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Done        bool      `json:"done"`
	CreatedAt   time.Time `json:"createdAt"`
}

type Store struct {
	mu     sync.Mutex
	tasks  []Task
	nextID int
	path   string
}

func newStore(path string) (*Store, error) {
	s := &Store{path: path, nextID: 1, tasks: []Task{}}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil && len(data) > 0 {
		if err := json.Unmarshal(data, &s.tasks); err != nil {
			return nil, err
		}
		for _, t := range s.tasks {
			if t.ID >= s.nextID {
				s.nextID = t.ID + 1
			}
		}
	} else {
		s.tasks = []Task{
			{ID: 1, Title: "Познакомиться с TaskFlow", Description: "Добавьте свою первую задачу и попробуйте отметить её выполненной.", Done: false, CreatedAt: time.Now()},
			{ID: 2, Title: "Составить план на неделю", Description: "Разбейте большие дела на небольшие шаги.", Done: true, CreatedAt: time.Now()},
		}
		s.nextID = 3
		if err := s.saveLocked(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0644)
}

func (s *Store) list(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.tasks)
}

func (s *Store) create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		http.Error(w, "Название задачи обязательно", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	task := Task{ID: s.nextID, Title: input.Title, Description: strings.TrimSpace(input.Description), CreatedAt: time.Now()}
	s.nextID++
	s.tasks = append(s.tasks, task)
	if err := s.saveLocked(); err != nil {
		http.Error(w, "Не удалось сохранить задачу", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

func (s *Store) update(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(r.URL.Path)
	if !ok {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}
	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Done        bool   `json:"done"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Некорректный JSON", http.StatusBadRequest)
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		http.Error(w, "Название задачи обязательно", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Title = input.Title
			s.tasks[i].Description = strings.TrimSpace(input.Description)
			s.tasks[i].Done = input.Done
			if err := s.saveLocked(); err != nil {
				http.Error(w, "Не удалось сохранить изменения", http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, s.tasks[i])
			return
		}
	}
	http.Error(w, "Задача не найдена", http.StatusNotFound)
}

func (s *Store) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := taskID(r.URL.Path)
	if !ok {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			if err := s.saveLocked(); err != nil {
				http.Error(w, "Не удалось сохранить изменения", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Задача не найдена", http.StatusNotFound)
}

func taskID(path string) (int, bool) {
	part := strings.TrimPrefix(path, "/api/tasks/")
	var id int
	_, err := fmtSscanf(part, "%d", &id)
	return id, err == nil && id > 0
}

func fmtSscanf(value, format string, target *int) (int, error) {
	var id int
	n, err := jsonNumber(value, &id)
	if err == nil {
		*target = id
	}
	return n, err
}

func jsonNumber(value string, target *int) (int, error) {
	var number int
	_, err := fmt.Sscanf(value, "%d", &number)
	if err == nil {
		*target = number
	}
	if err != nil {
		return 0, err
	}
	return 1, nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func main() {
	store, err := newStore("data/tasks.json")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "app": "TaskFlow API"})
	})
	mux.HandleFunc("/api/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			store.list(w, r)
		case http.MethodPost:
			store.create(w, r)
		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/tasks/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			store.update(w, r)
		case http.MethodDelete:
			store.delete(w, r)
		default:
			w.Header().Set("Allow", "PUT, DELETE")
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		}
	})

	// API и React работают с одного домена, поэтому CORS не требуется.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}

		staticDir := filepath.Join("frontend", "dist")
		requested := filepath.Clean(filepath.Join(staticDir, filepath.Clean("/"+r.URL.Path)))
		if info, err := os.Stat(requested); err == nil && !info.IsDir() {
			http.ServeFile(w, r, requested)
			return
		}

		// Возвращаем index.html для маршрутов React и неизвестных URL.
		http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("TaskFlow запущен на порту %s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
