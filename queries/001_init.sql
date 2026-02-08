-- Minimal schema for ghast template
-- This is a starting point - customize for your application

CREATE TABLE IF NOT EXISTS examples (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Insert a sample row
INSERT OR IGNORE INTO examples (id, name, description) VALUES (1, 'Welcome', 'This is a sample entry to get you started');
