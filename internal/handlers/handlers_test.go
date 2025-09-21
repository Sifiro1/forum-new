package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)

func TestHomeHandler(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open test db: %v", err)
	}
	defer db.Close()

	h := NewHandler(db)
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	h.HomeHandler(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}
