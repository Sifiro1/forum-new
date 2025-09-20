package handlers

import (
    "bytes"
    "database/sql"
    "net/http"
    "net/http/httptest"
    "testing"

    "golang.org/x/crypto/bcrypt"
    "github.com/google/uuid"
    _ "github.com/mattn/go-sqlite3"

    "forum/internal/database"
)

func TestLogin(t *testing.T) {
    // Initialize in-memory SQLite database for testing
    db, err := database.InitDB()
    if err != nil {
        t.Fatalf("Failed to initialize test database: %v", err)
    }
    defer db.Close()

    // Create a test user
    hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
    _, err = db.Exec("INSERT INTO users (username, email, password) VALUES (?, ?, ?)", "testuser", "test@example.com", hashedPassword)
    if err != nil {
        t.Fatalf("Failed to create test user: %v", err)
    }

    // Set up dependencies
    deps := &Dependencies{
        DB:             db,
        BcryptCompare:  bcrypt.CompareHashAndPassword,
        BcryptGenerate: bcrypt.GenerateFromPassword,
        UUIDNew:        uuid.New,
    }
    h := NewHandlers(deps)

    // Test successful login
    body := bytes.NewBufferString("username=testuser&password=password123")
    req, _ := http.NewRequest("POST", "/login", body)
    req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    rr := httptest.NewRecorder()
    h.Login(rr, req)

    if rr.Code != http.StatusSeeOther {
        t.Errorf("Expected status %d, got %d", http.StatusSeeOther, rr.Code)
    }

    // Test invalid password
    body = bytes.NewBufferString("username=testuser&password=wrongpassword")
    req, _ = http.NewRequest("POST", "/login", body)
    req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    rr = httptest.NewRecorder()
    h.Login(rr, req)

    if rr.Code != http.StatusUnauthorized {
        t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rr.Code)
    }
}