.PHONY: templ build dev test clean css css-watch check-deps

# =============================================================================
# Ghast Template - Build Automation
# =============================================================================
# This Makefile provides commands for building and developing the application.
# 
# NOTE: The example todo app schema (projects, tasks, assignees tables) and
# related API handlers in internal/handlers/todo_example.go are for REFERENCE
# ONLY. Remove them when implementing your actual application.
# =============================================================================

# Check development prerequisites
check-deps:
	@echo "Checking development prerequisites..."
	@echo "Required: Go 1.24+, templ, tailwindcss, air (optional)"
	@go version
	@which templ || echo "WARNING: templ not found. Install with: go install github.com/a-h/templ/cmd/templ@latest"
	@which tailwindcss || echo "WARNING: tailwindcss not found. Install from https://tailwindcss.com/docs/installation"
	@which air || echo "INFO: air not found. Install with: go install github.com/air-verse/air@latest"

# Generate Go code from templ templates
templ:
	@echo "Generating templ templates..."
	@templ generate

# Build Tailwind CSS
css:
	@echo "Building Tailwind CSS..."
	@tailwindcss -i src/tailwind/styles.css -o web/static/css/output.css

# Watch Tailwind CSS for changes
css-watch:
	@echo "Watching Tailwind CSS..."
	@tailwindcss -i src/tailwind/styles.css -o web/static/css/output.css --watch

# Build the application (with templ generation and CSS)
build: templ css
	@echo "Building ghast-app..."
	@go build -o bin/ghast-app ./cmd/cli

# Development mode with hot reload (air handles templ generation)
dev:
	@air

# Run tests
test: templ
	@echo "Running tests..."
	@go test ./... -v

# Run tests with coverage (for CI)
test-ci:
	@go test ./internal/... -coverprofile=coverage.out -covermode=atomic -v
	@go tool cover -func=coverage.out

# Clean build artifacts
clean:
	@rm -rf bin/
	@find . -name "*_templ.go" -type f -delete
	@rm -f web/static/css/output.css
	@echo "Cleaned build artifacts and generated templ files"

# Watch templ files for changes (useful for development)
templ-watch:
	@templ generate --watch
