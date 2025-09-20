package database

import (
    "database/sql"
    "os"
    "testing"

    _ "github.com/mattn/go-sqlite3"
)

func TestInitDB(t *testing.T) {
    // Use in-memory database for testing
    db, err := sql.Open("sqlite3", ":memory:")
    if err != nil {
        t.Fatalf("Failed to open in-memory database: %v", err)
    }
    defer db.Close()

    // Create a temporary migrations directory
    err = os.MkdirAll("./migrations", 0755)
    if err != nil {
        t.Fatalf("Failed to create migrations directory: %v", err)
    }

    // Create a temporary migration file
    migrationContent := `
        CREATE TABLE IF NOT EXISTS users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            username TEXT NOT NULL UNIQUE,
            email TEXT NOT NULL UNIQUE,
            password TEXT NOT NULL
        );
    `
    migrationFile := "./migrations/001_initial_schema.sql"
    err = os.WriteFile(migrationFile, []byte(migrationContent), 0644)
    if err != nil {
        t.Fatalf("Failed to write test migration file: %v", err)
    }
    defer os.Remove(migrationFile)

    // Test InitDB
    db, err = InitDB()
    if err != nil {
        t.Fatalf("InitDB failed: %v", err)
    }
    defer db.Close()

    // Verify table creation
    _, err = db.Exec("INSERT INTO users (username, email, password) VALUES (?, ?, ?)", "testuser", "test@example.com", "password")
    if err != nil {
        t.Fatalf("Failed to insert into users table: %v", err)
    }
}
