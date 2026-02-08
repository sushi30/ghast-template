# Ghast Template - Customization Guide

This guide walks you through customizing the Ghast Template for your specific application.

## Table of Contents

1. [Getting Started](#getting-started)
2. [Understanding the Example](#understanding-the-example)
3. [Building Your Application](#building-your-application)
4. [Common Customizations](#common-customizations)
5. [Deployment](#deployment)

## Getting Started

### 1. Remove Example Code (Optional)

The template includes a complete todo app as a reference. You can either:

**Option A: Remove immediately**
```bash
rm internal/handlers/todo_example.go
rm queries/002_example_todo_schema.sql
```

**Option B: Study first, then remove**
Use the todo app as a learning reference before implementing your own features.

### 2. Rename the Application

Update these files to reflect your application name:

**go.mod:**
```go
module github.com/yourusername/yourapp
```

**internal/cli/root.go:**
```go
Use:   "yourapp",
Short: "Your Application Description",
```

**Makefile:**
```makefile
go build -o bin/yourapp ./cmd/cli
```

**.air.toml:**
```toml
bin = "./bin/yourapp"
```

**Dockerfile:**
Update any references to the binary name.

### 3. Configure Environment

Copy and customize the environment file:

```bash
cp .env.example .env
```

Edit `.env` with your configuration:
```bash
# Server
PORT=8080

# Database
DATABASE_PATH=data/yourapp.db

# Static Files
STATIC_FILES_PATH=web/static

# Your custom settings
# API_KEY=xxx
# FEATURE_FLAG=true
```

## Understanding the Example

The todo app demonstrates:

### Database Design
```sql
-- Hierarchical data model
projects (1) → tasks (N) → assignees (optional N:1)

-- Key features demonstrated:
-- - Foreign key constraints
-- - CASCADE and SET NULL delete rules
-- - CHECK constraints for enums
-- - Default values
```

### Handler Patterns
```go
// 1. Struct with DB dependency
type TodoHandler struct {
    db *sql.DB
}

// 2. Constructor pattern
func NewTodoHandler(db *sql.DB) *TodoHandler {
    return &TodoHandler{db: db}
}

// 3. Route registration with chi router
func (h *TodoHandler) RegisterRoutes(r chi.Router) {
    r.Route("/api/projects", func(r chi.Router) {
        r.Get("/", h.ListProjects)
        r.Post("/", h.CreateProject)
    })
}

// 4. CRUD operations with JSON
func (h *TodoHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
    var p Project
    json.NewDecoder(r.Body).Decode(&p)
    
    result, _ := h.db.Exec(
        "INSERT INTO projects (name, description) VALUES (?, ?)",
        p.Name, p.Description,
    )
    p.ID, _ = result.LastInsertId()
    
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(p)
}
```

### Template Usage
```go
// In handlers/home.go
component := pages.Home(lang, dir, exampleName)
component.Render(r.Context(), w)
```

```templ
// In templates/pages/home.templ
templ Home(lang string, dir string, exampleName string) {
    @components.Layout("Home", lang, dir) {
        <h1>Welcome to { exampleName }</h1>
        @components.Button(components.ButtonProps{
            Text:  "Get Started",
            Theme: components.ButtonThemePrimary,
            Href:  "/api/projects",
        })
    }
}
```

## Building Your Application

### Step 1: Design Your Database

Edit `queries/001_init.sql`:

```sql
-- Remove example tables if not needed
DROP TABLE IF EXISTS tasks;
DROP TABLE IF EXISTS projects;
DROP TABLE IF EXISTS assignees;

-- Create your tables
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT UNIQUE NOT NULL,
    name TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    title TEXT NOT NULL,
    content TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
```

The migrations run automatically on startup.

### Step 2: Create Your Handlers

Create `internal/handlers/users.go`:

```go
package handlers

import (
    "database/sql"
    "encoding/json"
    "net/http"
    
    "github.com/go-chi/chi/v5"
)

type User struct {
    ID    int64  `json:"id"`
    Email string `json:"email"`
    Name  string `json:"name"`
}

type UserHandler struct {
    db *sql.DB
}

func NewUserHandler(db *sql.DB) *UserHandler {
    return &UserHandler{db: db}
}

func (h *UserHandler) RegisterRoutes(r chi.Router) {
    r.Route("/api/users", func(r chi.Router) {
        r.Get("/", h.ListUsers)
        r.Post("/", h.CreateUser)
        r.Route("/{userID}", func(r chi.Router) {
            r.Get("/", h.GetUser)
            r.Put("/", h.UpdateUser)
            r.Delete("/", h.DeleteUser)
        })
    })
}

// Implement the handler methods...
```

### Step 3: Register Routes

Edit `internal/server/server.go`:

```go
// Initialize your handlers
userHandler := handlers.NewUserHandler(db)

// Register routes
userHandler.RegisterRoutes(r)
```

### Step 4: Create Templates

Create `web/templates/pages/users.templ`:

```templ
package pages

import "github.com/ghast/template/web/templates/components"

templ UserList(users []User) {
    @components.Layout("Users", "en", "ltr") {
        <div class="container mx-auto p-4">
            <h1 class="text-2xl font-bold mb-4">Users</h1>
            <div class="grid gap-4">
                for _, user := range users {
                    <div class="p-4 bg-white rounded shadow">
                        <h2 class="font-semibold">{ user.Name }</h2>
                        <p class="text-gray-600">{ user.Email }</p>
                    </div>
                }
            </div>
        </div>
    }
}
```

Generate templates:
```bash
make templ
```

### Step 5: Add a Page Handler

Edit `internal/handlers/users.go`:

```go
import "github.com/yourusername/yourapp/web/templates/pages"

func (h *UserHandler) UserListPage(w http.ResponseWriter, r *http.Request) {
    // Fetch users from database
    rows, _ := h.db.Query("SELECT id, email, name FROM users")
    defer rows.Close()
    
    var users []User
    for rows.Next() {
        var u User
        rows.Scan(&u.ID, &u.Email, &u.Name)
        users = append(users, u)
    }
    
    // Render template
    component := pages.UserList(users)
    component.Render(r.Context(), w)
}
```

Register the page route in `RegisterRoutes`:
```go
r.Get("/users", h.UserListPage)  // HTML page
```

## Common Customizations

### Add Authentication

1. Add password field to users table:
```sql
ALTER TABLE users ADD COLUMN password_hash TEXT;
```

2. Create auth middleware:
```go
func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Check session/token
        // Set user in context if valid
        next.ServeHTTP(w, r)
    })
}
```

3. Apply to protected routes:
```go
r.With(AuthMiddleware).Get("/dashboard", dashboardHandler)
```

### Add Form Handling

HTML form with HTMX:
```templ
<form hx-post="/api/users" hx-target="#result">
    <input type="email" name="email" placeholder="Email" required />
    <input type="text" name="name" placeholder="Name" required />
    <button type="submit">Create User</button>
</form>
<div id="result"></div>
```

Handler:
```go
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
    email := r.FormValue("email")
    name := r.FormValue("name")
    
    // Insert and return partial HTML
    w.Header().Set("Content-Type", "text/html")
    w.Write([]byte("<div class='success'>User created!</div>"))
}
```

### Customize Tailwind

Edit `src/tailwind/styles.css`:

```css
@import 'tailwindcss';

@source "../web/templates/**/*.templ";
@source "../internal/**/*.go";

/* Add custom utilities */
@utility card {
  background-color: white;
  border-radius: 0.5rem;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  padding: 1.5rem;
}

@utility gradient-bg {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}
```

### Add Internationalization

Edit `internal/i18n/locales/en.toml`:
```toml
[Home]
  description = "Welcome to {{.AppName}}"

[Users]
  title = "User Management"
  create_button = "Create New User"
```

Use in templates:
```templ
<h1>{{ i18n.T(lang, "Users.title") }}</h1>
```

## Deployment

### Fly.io

1. **Create app and volume:**
```bash
fly apps create your-app-name
fly volumes create data -s 1 -r your-region
```

2. **Configure fly.toml:**
```toml
app = 'your-app-name'

[[mounts]]
  source = "data"
  destination = "/app/data"
```

3. **Set secrets:**
```bash
fly secrets set API_KEY=xxx
```

4. **Deploy:**
```bash
fly deploy
```

Or push to main branch for automatic deployment via GitHub Actions.

### Other Platforms

The Dockerfile is self-contained and should work on most container platforms:

```bash
# Build locally
docker build -t your-app .

# Run
docker run -p 8080:8080 -v $(pwd)/data:/app/data your-app
```

## Next Steps

- [ ] Remove example todo app code
- [ ] Design your database schema
- [ ] Create your first handler
- [ ] Build your first template
- [ ] Test locally with `make dev`
- [ ] Deploy to Fly.io

## Helpful Resources

- [Chi Router Documentation](https://go-chi.io/#/)
- [Templ Guide](https://templ.guide/)
- [Tailwind CSS Docs](https://tailwindcss.com/docs)
- [HTMX Documentation](https://htmx.org/docs/)
- [Alpine.js Docs](https://alpinejs.dev/start-here)
- [Fly.io Docs](https://fly.io/docs/)

---

**Happy building!** 🚀
