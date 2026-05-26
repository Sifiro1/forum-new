package database

import (
	"database/sql"
	"forum/internal/models"
)

// GetUserByUsername retrieves a user by username
func GetUserByUsername(db *sql.DB, username string) (*models.User, error) {
	query := "SELECT id, email, username, password_hash, created_at FROM users WHERE username = ?"
	row := db.QueryRow(query, username)

	var user models.User
	err := row.Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetUserByID retrieves a user by ID
func GetUserByID(db *sql.DB, userID int) (*models.User, error) {
	query := "SELECT id, email, username, password_hash, created_at FROM users WHERE id = ?"
	row := db.QueryRow(query, userID)

	var user models.User
	err := row.Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetUserPostCount returns the total number of posts by a user
func GetUserPostCount(db *sql.DB, userID int) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM posts WHERE user_id = ?", userID).Scan(&count)
	return count, err
}

// GetUserCommentCount returns the total number of comments by a user
func GetUserCommentCount(db *sql.DB, userID int) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM comments WHERE user_id = ?", userID).Scan(&count)
	return count, err
}

// GetUserLikeCount returns the total number of likes given by a user
func GetUserLikeCount(db *sql.DB, userID int) (int, error) {
	var count int
	query := `
		SELECT COUNT(*) FROM (
			SELECT 1 FROM post_likes WHERE user_id = ? AND is_like = 1
			UNION ALL
			SELECT 1 FROM comment_likes WHERE user_id = ? AND is_like = 1
		)
	`
	err := db.QueryRow(query, userID, userID).Scan(&count)
	return count, err
}

// GetUserDislikeCount returns the total number of dislikes given by a user
func GetUserDislikeCount(db *sql.DB, userID int) (int, error) {
	var count int
	query := `
		SELECT COUNT(*) FROM (
			SELECT 1 FROM post_likes WHERE user_id = ? AND is_like = 0
			UNION ALL
			SELECT 1 FROM comment_likes WHERE user_id = ? AND is_like = 0
		)
	`
	err := db.QueryRow(query, userID, userID).Scan(&count)
	return count, err
}
