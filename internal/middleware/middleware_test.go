package middleware

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	_ "github.com/mattn/go-sqlite3"
)

func TestAuthMiddleware(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}
	defer db.Close()

	// Set up sessions table
	db.Exec("CREATE TABLE sessions (id TEXT, user_id INTEGER, expires_at DATETIME)")

	mw := AuthMiddleware(db)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Protected"))
	}))

	// Test without session cookie
	req, _ := http.NewRequest("GET", "/protected", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Errorf("Expected redirect (status %d), got %d", http.StatusSeeOther, rr.Code)
	}
}