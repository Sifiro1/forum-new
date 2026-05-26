package database

import (
	"database/sql"
	"forum/internal/models"
	"log"
)

// GetCommentsByUserID returns all comments made by a specific user
func GetCommentsByUserID(db *sql.DB, userID int) ([]models.Comment, error) {
	query := `
		SELECT c.id, c.post_id, c.user_id, c.content, c.created_at, u.username
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.user_id = ?
		ORDER BY c.created_at DESC
	`

	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var comment models.Comment
		err := rows.Scan(
			&comment.ID, &comment.PostID, &comment.UserID,
			&comment.Content, &comment.CreatedAt, &comment.Username,
		)
		if err != nil {
			log.Printf("Failed to scan comment: %v", err)
			return nil, err
		}
		comments = append(comments, comment)
	}

	return comments, nil
}

// GetCommentCount returns the number of comments for a specific post
func GetCommentCount(db *sql.DB, postID int) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM comments WHERE post_id = ?", postID).Scan(&count)
	return count, err
}
