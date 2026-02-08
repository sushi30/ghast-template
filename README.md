# Ghast Template

A production-ready Go web application template for rapid development and deployment.

## Features

- **[Go](https://golang.org/)** - Modern Go backend with Chi router
- **[HTMX](https://htmx.org/)** - Dynamic HTML without heavy JavaScript frameworks
- **[SQLite](https://www.sqlite.org/)** - Embedded database with automatic migrations
- **[Tailwind CSS v4](https://tailwindcss.com/)** - Utility-first CSS with custom utilities
- **[templ](https://templ.guide/)** - Type-safe HTML templates
- **[Alpine.js](https://alpinejs.dev/)** - Lightweight JavaScript reactivity
- **[i18n](https://github.com/nicksnyder/go-i18n)** - Multi-language support
- **Hot Reload** - Air for automatic rebuilds during development
- **Production Ready** - Multi-stage Docker builds + CI/CD for Fly.io

## Quick Start

### Prerequisites

- [Go](https://golang.org/) 1.24 or later
- [templ](https://templ.guide/) CLI
- [tailwindcss](https://tailwindcss.com/) CLI v4
- [air](https://github.com/air-verse/air) (optional, for hot-reloading)

### Installation

1. **Clone and setup:**
   ```bash
   git clone https://github.com/ghast/template.git
   cd template
   cp .env.example .env
   ```

2. **Install tools:**
   ```bash
   go install github.com/a-h/templ/cmd/templ@latest
   # Install Tailwind CSS v4 from: https://tailwindcss.com/docs/installation
   ```

3. **Build and run:**
   ```bash
   make build
   ./bin/ghast-app server
   ```

4. **Or use hot-reload:**
   ```bash
   make dev
   ```

Visit [http://localhost:8080](http://localhost:8080)

## Development

### Available Make Commands

```bash
make check-deps    # Verify prerequisites
make build         # Build the application
make dev           # Run with hot-reload (air)
make test          # Run tests
make test-ci       # Run tests with coverage
make css           # Build Tailwind CSS
make css-watch     # Watch CSS for changes
make templ         # Generate templ files
make templ-watch   # Watch templ for changes
make clean         # Clean build artifacts
```

### Project Structure

```
.
├── cmd/cli/              # Application entry point
├── internal/
│   ├── cli/              # CLI commands
│   ├── database/         # Database & migrations
│   ├── handlers/         # HTTP handlers
│   │   ├── home.go       # Home page handler
│   │   └── todo_example.go  # REFERENCE: Example CRUD (remove me)
│   ├── i18n/             # Internationalization
│   └── server/           # HTTP server setup
├── queries/
│   ├── 001_init.sql      # Initial schema
│   └── 002_example_todo_schema.sql  # REFERENCE: Example schema (remove me)
├── web/
│   ├── static/css/       # Static assets
│   └── templates/
│       ├── components/   # Reusable components
│       │   ├── button.templ
│       │   └── layout.templ
│       └── pages/        # Page templates
│           └── home.templ
└── src/tailwind/styles.css  # Tailwind configuration
```

## Customization

See [TEMPLATE.md](TEMPLATE.md) for detailed customization guide.

### Key Files to Customize

1. **Database Schema** - `queries/*.sql`
2. **Handlers** - `internal/handlers/*.go`
3. **Templates** - `web/templates/**/*.templ`
4. **Configuration** - `.env`, `fly.toml`

### Remove Example Code

The template includes a complete todo app example with:
- Projects/Tasks/Assignees hierarchy
- Full CRUD API endpoints
- Database schema

**Remove these files when starting your project:**
- `internal/handlers/todo_example.go`
- `queries/002_example_todo_schema.sql`

## Deployment

### Fly.io (Configured)

1. **Setup:**
   ```bash
   fly apps create your-app-name
   fly volumes create your-volume-name -s 1 -r your-region
   fly secrets set FLY_API_TOKEN=your-token
   ```

2. **Update fly.toml:**
   - Change `app` to your app name
   - Change `source` in `[[mounts]]` to your volume name

3. **Deploy:**
   ```bash
   fly deploy
   ```

Or push to main branch - GitHub Actions will deploy automatically.

### Docker

```bash
docker build -t ghast-app .
docker run -p 8080:8080 ghast-app
```

## API Example

The template includes a reference todo API:

```bash
# List all projects
curl http://localhost:8080/api/projects

# Create a project
curl -X POST http://localhost:8080/api/projects \
  -H "Content-Type: application/json" \
  -d '{"name":"My Project","description":"A test project"}'

# List tasks with filters
curl "http://localhost:8080/api/tasks?project_id=1&status=todo"

# Create a task
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "project_id": 1,
    "title": "Implement feature",
    "status": "todo",
    "priority": "high"
  }'
```

**Remove the example API when building your application.**

## Technologies Explained

### HTMX + Alpine.js
- HTMX handles server interactions (AJAX, WebSockets)
- Alpine.js handles client-side reactivity
- Together they replace heavy JavaScript frameworks

### Templ
- Type-safe HTML templates compiled to Go code
- Compile-time checking prevents runtime template errors
- Full IDE support with autocomplete

### Tailwind CSS v4
- Utility-first CSS with zero runtime
- Custom utilities defined in `src/tailwind/styles.css`
- Compiled to static CSS at build time

## Contributing

1. Fork the repository
2. Create a feature branch
3. Run tests: `make test`
4. Submit a pull request

## License

MIT License - see LICENSE file for details.

---

**Built with Ghast Template** - A solid foundation for Go web applications.
