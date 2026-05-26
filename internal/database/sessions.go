package database

import (
	"database/sql"
	"time"
)

// GetUserSessions returns all active sessions for a user
func GetUserSessions(db *sql.DB, userID int) ([]struct {
	ID        string
	CreatedAt time.Time
	ExpiresAt time.Time
}, error) {
	query := `
		SELECT id, created_at, expires_at
		FROM sessions
		WHERE user_id = ? AND datetime(expires_at) > datetime('now')
		ORDER BY created_at DESC
	`

	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []struct {
		ID        string
		CreatedAt time.Time
		ExpiresAt time.Time
	}

	for rows.Next() {
		var s struct {
			ID        string
			CreatedAt time.Time
			ExpiresAt time.Time
		}
		var createdAtStr, expiresAtStr string

		if err := rows.Scan(&s.ID, &createdAtStr, &expiresAtStr); err != nil {
			return nil, err
		}

		s.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
		s.ExpiresAt, _ = time.Parse("2006-01-02 15:04:05", expiresAtStr)

		sessions = append(sessions, s)
	}

	return sessions, nil
}

// TerminateUserSession deletes a specific session belonging to a user
func TerminateUserSession(db *sql.DB, sessionID string, userID int) error {
	_, err := db.Exec("DELETE FROM sessions WHERE id = ? AND user_id = ?", sessionID, userID)
	return err
}

// TerminateAllOtherSessions deletes all sessions for a user except the current one
func TerminateAllOtherSessions(db *sql.DB, currentSessionID string, userID int) error {
	_, err := db.Exec("DELETE FROM sessions WHERE user_id = ? AND id != ?", userID, currentSessionID)
	return err
}
