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

    // Create a temporary migrations file
    migrationContent := `
        CREATE TABLE IF NOT EXISTS users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            username TEXT NOT NULL UNIQUE,
            email TEXT NOT NULL UNIQUE,
            password TEXT NOT NULL
        );
    `
    err = os.WriteFile("test_migration.sql", []byte(migrationContent), 0644)
    if err != nil {
        t.Fatalf("Failed to write test migration file: %v", err)
    }
    defer os.Remove("test_migration.sql")

    // Test InitDB with a temporary migration file
    originalMigrationFile := "./migrations/001_initial_schema.sql"
    err = os.Rename("test_migration.sql", originalMigrationFile)
    if err != nil {
        t.Fatalf("Failed to rename test migration file: %v", err)
    }
    defer os.Rename(originalMigrationFile, "test_migration.sql")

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
