package database

import (
    "database/sql"
    "fmt"
    "os"

    _ "github.com/mattn/go-sqlite3"
)

func InitDB() (*sql.DB, error) {
    dbPath := os.Getenv("DB_PATH")
    if dbPath == "" {
        dbPath = "./data/forum.db"
    }
    db, err := sql.Open("sqlite3", dbPath)
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
    }

    // Read and execute migration file
    migrationFile := "./migrations/001_initial_schema.sql"
    migrationSQL, err := os.ReadFile(migrationFile)
    if err != nil {
        db.Close()
        return nil, fmt.Errorf("failed to read migration file: %w", err)
    }

    _, err = db.Exec(string(migrationSQL))
    if err != nil {
        db.Close()
        return nil, fmt.Errorf("failed to execute migrations: %w", err)
    }

    return db, nil
}