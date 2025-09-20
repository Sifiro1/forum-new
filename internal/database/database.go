package database

import (
    "database/sql"
    "fmt"
    "io/ioutil"
    "log"

    _ "github.com/mattn/go-sqlite3"
)

func InitDB() (*sql.DB, error) {
    dbPath := "./data/forum.db"
    db, err := sql.Open("sqlite3", dbPath)
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
    }

    // Read and execute migration file
    migrationFile := "./migrations/001_initial_schema.sql"
    migrationSQL, err := ioutil.ReadFile(migrationFile)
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