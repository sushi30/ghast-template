package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// Open creates a new database connection
func Open(dbPath string) (*sql.DB, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath+"?_fk=1")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// Close closes the database connection
func Close(db *sql.DB) error {
	if db != nil {
		return db.Close()
	}
	return nil
}

// Migrate runs database migrations from SQL files
func Migrate(db *sql.DB) error {
	// ============================================================================
	// EXAMPLE SCHEMA INCLUDED FOR REFERENCE
	// ============================================================================
	// The following schema includes a minimal template table plus an example
	// todo app with projects/tasks/assignees hierarchy. Remove the example
	// tables (projects, tasks, assignees) when implementing your actual application.
	// ============================================================================

	initSQL := `-- Minimal schema for ghast template
CREATE TABLE IF NOT EXISTS examples (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

INSERT OR IGNORE INTO examples (id, name, description) VALUES (1, 'Welcome', 'This is a sample entry to get you started');

-- ============================================================================
-- EXAMPLE: TODO APP SCHEMA (REMOVE WHEN IMPLEMENTING YOUR APPLICATION)
-- ============================================================================
-- Projects table - top level organization
CREATE TABLE IF NOT EXISTS projects (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    status TEXT DEFAULT 'active' CHECK (status IN ('active', 'archived', 'completed')),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Assignees table - people who can be assigned tasks
CREATE TABLE IF NOT EXISTS assignees (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL,
    avatar_url TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Tasks table - individual todo items linked to projects and assignees
CREATE TABLE IF NOT EXISTS tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id INTEGER NOT NULL,
    assignee_id INTEGER,
    title TEXT NOT NULL,
    description TEXT,
    status TEXT DEFAULT 'todo' CHECK (status IN ('todo', 'in_progress', 'review', 'done')),
    priority TEXT DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high', 'urgent')),
    due_date DATE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    FOREIGN KEY (assignee_id) REFERENCES assignees(id) ON DELETE SET NULL
);

-- Sample data for demonstration
INSERT OR IGNORE INTO projects (id, name, description, status) VALUES 
    (1, 'Website Redesign', 'Complete overhaul of company website', 'active'),
    (2, 'Mobile App', 'iOS and Android application development', 'active'),
    (3, 'Database Migration', 'Move from MySQL to PostgreSQL', 'archived');

INSERT OR IGNORE INTO assignees (id, name, email) VALUES 
    (1, 'Alice Johnson', 'alice@example.com'),
    (2, 'Bob Smith', 'bob@example.com'),
    (3, 'Carol White', 'carol@example.com');

INSERT OR IGNORE INTO tasks (id, project_id, assignee_id, title, description, status, priority, due_date) VALUES 
    (1, 1, 1, 'Design homepage mockup', 'Create Figma designs for new homepage', 'done', 'high', '2024-01-15'),
    (2, 1, 2, 'Implement navigation', 'Build responsive navigation component', 'in_progress', 'medium', '2024-01-20'),
    (3, 1, NULL, 'Write content', 'Draft copy for all main pages', 'todo', 'medium', '2024-01-25'),
    (4, 2, 3, 'Setup React Native project', 'Initialize repo with proper structure', 'done', 'high', '2024-01-10'),
    (5, 2, 1, 'Design user auth flow', 'Login/register screens and logic', 'in_progress', 'urgent', '2024-01-18'),
    (6, 2, 2, 'Configure push notifications', 'Setup Firebase Cloud Messaging', 'todo', 'low', '2024-02-01');
`

	_, err := db.Exec(initSQL)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}
