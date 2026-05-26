package database

import (
	"database/sql"
	"fmt"
	"forum/internal/models"
	"log"
	"strings"
)

// CreatePost inserts a new post and returns its ID
func CreatePost(db *sql.DB, userID int, title, content string) (int, error) {
	log.Printf("=== DATABASE CREATE POST DEBUG ===")
	log.Printf("UserID: %d, Title: '%s', Content length: %d", userID, title, len(content))

	query := `INSERT INTO posts (user_id, title, content, created_at) VALUES (?, ?, ?, datetime('now'))`
	result, err := db.Exec(query, userID, title, content)
	if err != nil {
		log.Printf("Database insert error: %v", err)
		return 0, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		log.Printf("Failed to get last insert ID: %v", err)
		return 0, err
	}

	log.Printf("Successfully created post with ID: %d", int(postID))
	return int(postID), nil
}

// GetPostByID retrieves a single post by its ID
func GetPostByID(db *sql.DB, postID int) (*models.Post, error) {
	query := `
		SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = ?
	`

	var post models.Post
	err := db.QueryRow(query, postID).Scan(
		&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content, &post.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &post, nil
}

// GetAllPosts returns all posts ordered by newest first
func GetAllPosts(db *sql.DB) ([]models.Post, error) {
	query := `
		SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.username
		FROM posts p
		JOIN users u ON p.user_id = u.id
		ORDER BY p.created_at DESC
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanPostRows(db, rows)
}

// GetPostsByUserID returns all posts created by a specific user
func GetPostsByUserID(db *sql.DB, userID int) ([]models.Post, error) {
	query := `
		SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.username
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.user_id = ?
		ORDER BY p.created_at DESC
	`

	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanPostRows(db, rows)
}

// GetPostsByCategory returns posts linked to a single category
func GetPostsByCategory(db *sql.DB, categoryID int) ([]models.Post, error) {
	query := `
		SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.username
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN post_categories pc ON p.id = pc.post_id
		WHERE pc.category_id = ?
		ORDER BY p.created_at DESC
	`

	rows, err := db.Query(query, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanPostRows(db, rows)
}

// GetPostsByCategories returns posts linked to any of the given category IDs
func GetPostsByCategories(db *sql.DB, categoryIDs []int) ([]models.Post, error) {
	if len(categoryIDs) == 0 {
		return []models.Post{}, nil
	}

	placeholders := make([]string, len(categoryIDs))
	args := make([]interface{}, len(categoryIDs))
	for i, id := range categoryIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT DISTINCT p.id, p.user_id, p.title, p.content, p.created_at, u.username
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN post_categories pc ON p.id = pc.post_id
		WHERE pc.category_id IN (%s)
		ORDER BY p.created_at DESC
	`, strings.Join(placeholders, ","))

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanPostRows(db, rows)
}

// GetPostsByUserIDAndCategories returns a user's posts filtered by categories
func GetPostsByUserIDAndCategories(db *sql.DB, userID int, categoryIDs []int) ([]models.Post, error) {
	if len(categoryIDs) == 0 {
		return GetPostsByUserID(db, userID)
	}

	placeholders := strings.Repeat("?,", len(categoryIDs)-1) + "?"
	query := fmt.Sprintf(`
		SELECT DISTINCT p.id, p.user_id, p.title, p.content, p.created_at, u.username
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN post_categories pc ON p.id = pc.post_id
		WHERE p.user_id = ? AND pc.category_id IN (%s)
		ORDER BY p.created_at DESC
	`, placeholders)

	args := make([]interface{}, 1+len(categoryIDs))
	args[0] = userID
	for i, catID := range categoryIDs {
		args[i+1] = catID
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanPostRows(db, rows)
}

// GetLikedPosts returns all posts liked by a user
func GetLikedPosts(db *sql.DB, userID int) ([]models.Post, error) {
	rows, err := db.Query(`
		SELECT p.id, p.title, p.content, p.user_id, u.username, p.created_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN post_likes l ON p.id = l.post_id
		WHERE l.user_id = ? AND l.is_like = 1
		ORDER BY p.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanLikedPostRows(db, rows)
}

// GetLikedPostsByCategories returns a user's liked posts filtered by categories
func GetLikedPostsByCategories(db *sql.DB, userID int, categoryIDs []int) ([]models.Post, error) {
	if len(categoryIDs) == 0 {
		return GetLikedPosts(db, userID)
	}

	placeholders := strings.Repeat("?,", len(categoryIDs)-1) + "?"
	query := fmt.Sprintf(`
		SELECT DISTINCT p.id, p.title, p.content, p.user_id, u.username, p.created_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN post_likes l ON p.id = l.post_id
		JOIN post_categories pc ON p.id = pc.post_id
		WHERE l.user_id = ? AND l.is_like = 1 AND pc.category_id IN (%s)
		ORDER BY p.created_at DESC
	`, placeholders)

	args := make([]interface{}, 1+len(categoryIDs))
	args[0] = userID
	for i, catID := range categoryIDs {
		args[i+1] = catID
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanLikedPostRows(db, rows)
}

// scanPostRows scans rows with column order: id, user_id, title, content, created_at, username
func scanPostRows(db *sql.DB, rows *sql.Rows) ([]models.Post, error) {
	var posts []models.Post
	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt, &post.Username); err != nil {
			return nil, err
		}
		enrichPost(db, &post)
		posts = append(posts, post)
	}
	return posts, nil
}

// scanLikedPostRows scans rows with column order: id, title, content, user_id, username, created_at
func scanLikedPostRows(db *sql.DB, rows *sql.Rows) ([]models.Post, error) {
	var posts []models.Post
	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.UserID, &post.Username, &post.CreatedAt); err != nil {
			return nil, err
		}
		enrichPost(db, &post)
		posts = append(posts, post)
	}
	return posts, nil
}

// enrichPost loads categories, likes and comment count for a post
func enrichPost(db *sql.DB, post *models.Post) {
	if cats, err := GetCategoriesForPost(db, post.ID); err == nil {
		post.Categories = cats
	} else {
		log.Printf("Failed to get categories for post %d: %v", post.ID, err)
	}

	if likes, dislikes, err := GetPostLikesDislikesCount(db, post.ID); err == nil {
		post.Likes = likes
		post.Dislikes = dislikes
	} else {
		log.Printf("Failed to get likes/dislikes for post %d: %v", post.ID, err)
	}

	if count, err := GetCommentCount(db, post.ID); err == nil {
		post.CommentCount = count
	} else {
		log.Printf("Failed to get comment count for post %d: %v", post.ID, err)
	}
}
