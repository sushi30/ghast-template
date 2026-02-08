// ============================================================================
// EXAMPLE HANDLERS - TODO APP WITH PROJECTS/TASKS/ASSIGNEES
// ============================================================================
// This is a REFERENCE EXAMPLE showing how to implement CRUD handlers.
// You can remove this entire file when implementing your actual application.
// ============================================================================

package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

// Project represents a project in the todo app
type Project struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Assignee represents a person who can be assigned tasks
type Assignee struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	AvatarURL string    `json:"avatar_url,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Task represents a todo item
type Task struct {
	ID          int64      `json:"id"`
	ProjectID   int64      `json:"project_id"`
	AssigneeID  *int64     `json:"assignee_id,omitempty"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	// Joined fields
	AssigneeName *string `json:"assignee_name,omitempty"`
	ProjectName  *string `json:"project_name,omitempty"`
}

// TodoHandler handles CRUD operations for the todo app
type TodoHandler struct {
	db *sql.DB
}

// NewTodoHandler creates a new todo handler
func NewTodoHandler(db *sql.DB) *TodoHandler {
	return &TodoHandler{db: db}
}

// RegisterRoutes registers all todo routes
func (h *TodoHandler) RegisterRoutes(r chi.Router) {
	r.Route("/api/projects", func(r chi.Router) {
		r.Get("/", h.ListProjects)
		r.Post("/", h.CreateProject)
		r.Route("/{projectID}", func(r chi.Router) {
			r.Get("/", h.GetProject)
			r.Put("/", h.UpdateProject)
			r.Delete("/", h.DeleteProject)
			r.Get("/tasks", h.GetProjectTasks)
		})
	})

	r.Route("/api/tasks", func(r chi.Router) {
		r.Get("/", h.ListTasks)
		r.Post("/", h.CreateTask)
		r.Route("/{taskID}", func(r chi.Router) {
			r.Get("/", h.GetTask)
			r.Put("/", h.UpdateTask)
			r.Delete("/", h.DeleteTask)
		})
	})

	r.Route("/api/assignees", func(r chi.Router) {
		r.Get("/", h.ListAssignees)
		r.Post("/", h.CreateAssignee)
	})
}

// ListProjects returns all projects
func (h *TodoHandler) ListProjects(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(`
		SELECT id, name, description, status, created_at, updated_at 
		FROM projects 
		ORDER BY created_at DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var p Project
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Status, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		projects = append(projects, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(projects)
}

// GetProject returns a single project by ID
func (h *TodoHandler) GetProject(w http.ResponseWriter, r *http.Request) {
	projectID, err := strconv.ParseInt(chi.URLParam(r, "projectID"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid project ID", http.StatusBadRequest)
		return
	}

	var p Project
	err = h.db.QueryRow(`
		SELECT id, name, description, status, created_at, updated_at 
		FROM projects 
		WHERE id = ?
	`, projectID).Scan(&p.ID, &p.Name, &p.Description, &p.Status, &p.CreatedAt, &p.UpdatedAt)

	if err == sql.ErrNoRows {
		http.Error(w, "Project not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// CreateProject creates a new project
func (h *TodoHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var p Project
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.db.Exec(`
		INSERT INTO projects (name, description, status) 
		VALUES (?, ?, ?)
	`, p.Name, p.Description, p.Status)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	p.ID, _ = result.LastInsertId()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

// UpdateProject updates an existing project
func (h *TodoHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	projectID, err := strconv.ParseInt(chi.URLParam(r, "projectID"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid project ID", http.StatusBadRequest)
		return
	}

	var p Project
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err = h.db.Exec(`
		UPDATE projects 
		SET name = ?, description = ?, status = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, p.Name, p.Description, p.Status, projectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	p.ID = projectID
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// DeleteProject deletes a project
func (h *TodoHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	projectID, err := strconv.ParseInt(chi.URLParam(r, "projectID"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid project ID", http.StatusBadRequest)
		return
	}

	_, err = h.db.Exec("DELETE FROM projects WHERE id = ?", projectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ListTasks returns all tasks with optional filtering
func (h *TodoHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	// Optional filters
	projectID := r.URL.Query().Get("project_id")
	assigneeID := r.URL.Query().Get("assignee_id")
	status := r.URL.Query().Get("status")

	query := `
		SELECT t.id, t.project_id, t.assignee_id, t.title, t.description, 
		       t.status, t.priority, t.due_date, t.created_at, t.updated_at,
		       a.name as assignee_name, p.name as project_name
		FROM tasks t
		LEFT JOIN assignees a ON t.assignee_id = a.id
		LEFT JOIN projects p ON t.project_id = p.id
		WHERE 1=1
	`
	var args []interface{}

	if projectID != "" {
		query += " AND t.project_id = ?"
		args = append(args, projectID)
	}
	if assigneeID != "" {
		query += " AND t.assignee_id = ?"
		args = append(args, assigneeID)
	}
	if status != "" {
		query += " AND t.status = ?"
		args = append(args, status)
	}

	query += " ORDER BY t.created_at DESC"

	rows, err := h.db.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		var assigneeName, projectName sql.NullString
		err := rows.Scan(
			&t.ID, &t.ProjectID, &t.AssigneeID, &t.Title, &t.Description,
			&t.Status, &t.Priority, &t.DueDate, &t.CreatedAt, &t.UpdatedAt,
			&assigneeName, &projectName,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if assigneeName.Valid {
			t.AssigneeName = &assigneeName.String
		}
		if projectName.Valid {
			t.ProjectName = &projectName.String
		}
		tasks = append(tasks, t)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

// GetTask returns a single task by ID
func (h *TodoHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "taskID"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	var t Task
	var assigneeName, projectName sql.NullString
	err = h.db.QueryRow(`
		SELECT t.id, t.project_id, t.assignee_id, t.title, t.description, 
		       t.status, t.priority, t.due_date, t.created_at, t.updated_at,
		       a.name as assignee_name, p.name as project_name
		FROM tasks t
		LEFT JOIN assignees a ON t.assignee_id = a.id
		LEFT JOIN projects p ON t.project_id = p.id
		WHERE t.id = ?
	`, taskID).Scan(
		&t.ID, &t.ProjectID, &t.AssigneeID, &t.Title, &t.Description,
		&t.Status, &t.Priority, &t.DueDate, &t.CreatedAt, &t.UpdatedAt,
		&assigneeName, &projectName,
	)

	if err == sql.ErrNoRows {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if assigneeName.Valid {
		t.AssigneeName = &assigneeName.String
	}
	if projectName.Valid {
		t.ProjectName = &projectName.String
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}

// CreateTask creates a new task
func (h *TodoHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var t Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.db.Exec(`
		INSERT INTO tasks (project_id, assignee_id, title, description, status, priority, due_date) 
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, t.ProjectID, t.AssigneeID, t.Title, t.Description, t.Status, t.Priority, t.DueDate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	t.ID, _ = result.LastInsertId()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(t)
}

// UpdateTask updates an existing task
func (h *TodoHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "taskID"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	var t Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err = h.db.Exec(`
		UPDATE tasks 
		SET project_id = ?, assignee_id = ?, title = ?, description = ?, 
		    status = ?, priority = ?, due_date = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, t.ProjectID, t.AssigneeID, t.Title, t.Description, t.Status, t.Priority, t.DueDate, taskID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	t.ID = taskID
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}

// DeleteTask deletes a task
func (h *TodoHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "taskID"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	_, err = h.db.Exec("DELETE FROM tasks WHERE id = ?", taskID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetProjectTasks returns all tasks for a specific project
func (h *TodoHandler) GetProjectTasks(w http.ResponseWriter, r *http.Request) {
	projectID, err := strconv.ParseInt(chi.URLParam(r, "projectID"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid project ID", http.StatusBadRequest)
		return
	}

	rows, err := h.db.Query(`
		SELECT t.id, t.project_id, t.assignee_id, t.title, t.description, 
		       t.status, t.priority, t.due_date, t.created_at, t.updated_at,
		       a.name as assignee_name
		FROM tasks t
		LEFT JOIN assignees a ON t.assignee_id = a.id
		WHERE t.project_id = ?
		ORDER BY t.created_at DESC
	`, projectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		var assigneeName sql.NullString
		err := rows.Scan(
			&t.ID, &t.ProjectID, &t.AssigneeID, &t.Title, &t.Description,
			&t.Status, &t.Priority, &t.DueDate, &t.CreatedAt, &t.UpdatedAt,
			&assigneeName,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if assigneeName.Valid {
			t.AssigneeName = &assigneeName.String
		}
		tasks = append(tasks, t)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

// ListAssignees returns all assignees
func (h *TodoHandler) ListAssignees(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(`
		SELECT id, name, email, avatar_url, created_at 
		FROM assignees 
		ORDER BY name
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var assignees []Assignee
	for rows.Next() {
		var a Assignee
		var avatarURL sql.NullString
		err := rows.Scan(&a.ID, &a.Name, &a.Email, &avatarURL, &a.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if avatarURL.Valid {
			a.AvatarURL = avatarURL.String
		}
		assignees = append(assignees, a)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(assignees)
}

// CreateAssignee creates a new assignee
func (h *TodoHandler) CreateAssignee(w http.ResponseWriter, r *http.Request) {
	var a Assignee
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.db.Exec(`
		INSERT INTO assignees (name, email, avatar_url) 
		VALUES (?, ?, ?)
	`, a.Name, a.Email, a.AvatarURL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	a.ID, _ = result.LastInsertId()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(a)
}
