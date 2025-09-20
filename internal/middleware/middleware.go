package middleware

import (
	"database/sql"
	"net/http"
	"time"
)
func AuthMiddleware(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check session cookie and validate in sessions table
			// If invalid, redirect to /login
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		})
	}
}

// RequireAuth middleware checks if user is authenticated
func RequireAuth(next http.Handler, db *sql.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get session cookie
		cookie, err := r.Cookie("session_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Check if session exists and is valid
		var userID int
		var expiresAt time.Time
		query := "SELECT user_id, expires_at FROM sessions WHERE id = ?"
		err = db.QueryRow(query, cookie.Value).Scan(&userID, &expiresAt)
		if err != nil {
			// Invalid session, redirect to login
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Check if session has expired
		if time.Now().After(expiresAt) {
			// Delete expired session
			db.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Session is valid, proceed to next handler
		next.ServeHTTP(w, r)
	})
}

// GetUserIDFromSession returns the user ID from the session cookie
func GetUserIDFromSession(r *http.Request, db *sql.DB) (int, error) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return 0, err
	}

	var userID int
	var expiresAt time.Time
	query := "SELECT user_id, expires_at FROM sessions WHERE id = ?"
	err = db.QueryRow(query, cookie.Value).Scan(&userID, &expiresAt)
	if err != nil {
		return 0, err
	}

	// Check if session has expired
	if time.Now().After(expiresAt) {
		return 0, sql.ErrNoRows
	}

	return userID, nil
}
