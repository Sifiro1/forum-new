package middleware

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// GetUserIDFromSession gets user ID from session cookie
func GetUserIDFromSession(r *http.Request, db *sql.DB) (int, error) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0, fmt.Errorf("no session")
	}

	var userID int
	var expiresAt time.Time
	query := "SELECT user_id, expires_at FROM sessions WHERE id = ?"
	err = db.QueryRow(query, cookie.Value).Scan(&userID, &expiresAt)
	if err != nil {
		return 0, fmt.Errorf("invalid session")
	}

	if time.Now().After(expiresAt) {
		// Clean up expired session
		db.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)
		return 0, fmt.Errorf("session expired")
	}

	return userID, nil
}

// IsUserLoggedIn checks if user is logged in
func IsUserLoggedIn(r *http.Request, db *sql.DB) bool {
	_, err := GetUserIDFromSession(r, db)
	return err == nil
}

// RequireAuth is middleware that requires authentication
func RequireAuth(next http.HandlerFunc, db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, err := GetUserIDFromSession(r, db)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	}
}