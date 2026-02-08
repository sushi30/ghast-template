# =============================================================================
# Ghast Template - Multi-Stage Dockerfile
# =============================================================================
# This Dockerfile builds a production-ready container image.
# 
# NOTE: The application includes an EXAMPLE todo app with projects/tasks/assignees
# hierarchy (see internal/handlers/todo_example.go and queries/002_example_todo_schema.sql).
# Remove these files when implementing your actual application.
# =============================================================================

# Set default Go version for FROM expansion (must be before first FROM)
ARG GO_VERSION=1.24

# Stage 1: Go builder - generate templates and build the binary
FROM golang:${GO_VERSION}-bookworm as builder
WORKDIR /app

# Download modules first for caching
COPY go.mod go.sum ./
RUN go env -w GOPROXY=https://proxy.golang.org && go mod download

# Install templ CLI
RUN go install github.com/a-h/templ/cmd/templ@v0.3.977

# Copy the rest of the source
COPY . .

# Generate templ files
RUN $(go env GOPATH)/bin/templ generate

# Build the app (CGO enabled for sqlite driver)
RUN CGO_ENABLED=1 go build -v -o /run-app ./cmd/cli

# Stage 2: CSS (Tailwind) builder using standalone binary
FROM debian:bookworm-slim as css
WORKDIR /app

# Install curl to download Tailwind standalone binary
RUN apt-get update && apt-get install -y curl && rm -rf /var/lib/apt/lists/*

# Download Tailwind v4.1.18 standalone binary (Linux x64)
RUN curl -sLO https://github.com/tailwindlabs/tailwindcss/releases/download/v4.1.18/tailwindcss-linux-x64 \
    && chmod +x tailwindcss-linux-x64

# Copy source CSS and templates (uses @source directives in CSS for content scanning)
COPY src ./src
# Copy GENERATED templates from builder stage (includes _templ.go files with actual CSS classes)
COPY --from=builder /app/web ./web
# Copy internal Go files for content scanning
COPY internal ./internal

# Build CSS using standalone binary
RUN ./tailwindcss-linux-x64 -i src/tailwind/styles.css -o web/static/css/output.css --minify

# Final runtime image
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/* \
    && useradd -m -u 1000 appuser || true
WORKDIR /app

# Copy the built binary
COPY --from=builder /run-app /usr/local/bin/run-app

# Set static files path for production
ENV STATIC_FILES_PATH=/app/web/static

# Copy templates and static assets (including CSS output from css stage)
COPY --from=builder /app/web /app/web
COPY --from=css /app/web/static/css/output.css /app/web/static/css/output.css

# Ensure data directory exists for SQLite (will be mounted by Fly.io)
RUN mkdir -p /app/data && chown -R appuser:appuser /app

USER appuser
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/run-app"]
CMD ["server", "--port", "8080", "--db", "data/app.db"]
