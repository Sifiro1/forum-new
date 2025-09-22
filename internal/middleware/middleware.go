package middleware

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"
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

func CreateSession(w http.ResponseWriter, db *sql.DB, userID int) error {
	// генерируем случайный ID для сессии
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	sessionID := hex.EncodeToString(b)

	expiresAt := time.Now().Add(24 * time.Hour) // срок действия 1 день

	// записываем в таблицу sessions
	_, err := db.Exec(
		"INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)",
		sessionID, userID, expiresAt,
	)
	if err != nil {
		return err
	}

	// устанавливаем cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id", // совпадает с GetUserIDFromSession
		Value:    sessionID,
		Expires:  expiresAt,
		Path:     "/",
		HttpOnly: true,
	})
	return nil
}
