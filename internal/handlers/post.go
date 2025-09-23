package handlers

import (
	"database/sql"
	"errors"
	"forum/internal/database"
	"forum/internal/middleware"
	"forum/internal/models"
	"forum/internal/utils"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func CreatePost(db *sql.DB, userID int, title, content string) (int, error) {
	query := "INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)"
	result, err := db.Exec(query, userID, title, content)
	if err != nil {
		return 0, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	log.Printf("New post created in DB with ID: %d, userID: %d, title: %s", postID, userID, title)
	return int(postID), nil
}

// PostHandler displays individual post with comments
func (h *Handler) PostHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("=== POST HANDLER DEBUG ===")

	// Extract post ID from URL path /post/{id}
	path := strings.TrimPrefix(r.URL.Path, "/post/")
	postIDStr := strings.TrimSuffix(path, "/")

	log.Printf("URL path: %s, extracted postIDStr: '%s'", r.URL.Path, postIDStr)

	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		log.Printf("Failed to parse post ID '%s': %v", postIDStr, err)
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	log.Printf("Parsed post ID: %d", postID)

	// Get post details
	post, err := h.getPostByID(postID)
	if err != nil {
		log.Printf("Failed to get post by ID %d: %v", postID, err)
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	log.Printf("Retrieved post: ID=%d, Title='%s', Categories=%v", post.ID, post.Title, post.Categories)

	// Get comments for the post
	comments, err := h.getCommentsByPostID(postID)
	if err != nil {
		log.Printf("Failed to get comments for post %d: %v", postID, err)
		http.Error(w, "Failed to load comments", http.StatusInternalServerError)
		return
	}

	log.Printf("Retrieved %d comments", len(comments))

	// Check if user is logged in and get user data
	var user *models.User
	var isLoggedIn bool
	if userID, err := middleware.GetUserIDFromSession(r, h.db); err == nil {
		user, _ = database.GetUserByID(h.db, userID)
		isLoggedIn = true
		log.Printf("User logged in: ID=%d, Username=%s", user.ID, user.Username)
	} else {
		log.Printf("No user session found: %v", err)
	}

	data := struct {
		Post       models.Post
		Comments   []models.Comment
		IsLoggedIn bool
		User       *models.User
	}{
		Post:       *post,
		Comments:   comments,
		IsLoggedIn: isLoggedIn,
		User:       user,
	}

	log.Printf("Preparing to execute template with data: Post.ID=%d, IsLoggedIn=%v", data.Post.ID, data.IsLoggedIn)

	tmpl, err := template.New("post").Funcs(utils.TemplateFuncs()).ParseFiles("templates/post.html")
	if err != nil {
		log.Printf("Error parsing template templates/post.html: %v", err)
		http.Error(w, "Template parsing error", http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Error executing template templates/post.html: %v", err)
		http.Error(w, "Template execution error", http.StatusInternalServerError)
		return
	}

	log.Printf("Template executed successfully")
}

func (h *Handler) getPostByID(postID int) (*models.Post, error) {
	query := `
		SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = ?
	`

	var post models.Post
	err := h.db.QueryRow(query, postID).Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content, &post.CreatedAt)
	if err != nil {
		return nil, err
	}

	// Get categories for this post
	post.Categories = h.getPostCategories(post.ID)

	// Get likes and dislikes
	post.Likes, post.Dislikes = h.getPostLikesDislikes(post.ID)

	return &post, nil
}

func UpdatePost(db *sql.DB, postID int, title, content string) error {
	query := "UPDATE posts SET title = ?, content = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?"
	result, err := db.Exec(query, title, content, postID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("no post found to update")
	}
	return nil
}

// DeletePost удаляет пост по его ID
func DeletePost(db *sql.DB, postID int) error {
	query := "DELETE FROM posts WHERE id = ?"
	result, err := db.Exec(query, postID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("no post found to delete")
	}
	return nil
}

func (h *Handler) getCommentsByPostID(postID int) ([]models.Comment, error) {
	query := `
		SELECT c.id, c.post_id, c.user_id, u.username, c.content, c.created_at
		FROM comments c
		JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC
	`

	rows, err := h.db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var comment models.Comment
		err := rows.Scan(&comment.ID, &comment.PostID, &comment.UserID, &comment.Username, &comment.Content, &comment.CreatedAt)
		if err != nil {
			return nil, err
		}

		// Get likes and dislikes for comments
		comment.Likes, comment.Dislikes = h.getCommentLikesDislikes(comment.ID)

		comments = append(comments, comment)
	}

	return comments, nil
}

func (h *Handler) getCommentLikesDislikes(commentID int) (int, int) {
	var likes, dislikes int

	query := "SELECT COUNT(*) FROM comment_likes WHERE comment_id = ? AND is_like = 1"
	h.db.QueryRow(query, commentID).Scan(&likes)

	query = "SELECT COUNT(*) FROM comment_likes WHERE comment_id = ? AND is_like = 0"
	h.db.QueryRow(query, commentID).Scan(&dislikes)

	return likes, dislikes
}

// getPostCategories retrieves the categories for a post
func (h *Handler) getPostCategories(postID int) []string {
	var categories []string

	query := `
		SELECT c.name 
		FROM categories c
		JOIN post_categories pc ON c.id = pc.category_id
		WHERE pc.post_id = ?
	`

	rows, err := h.db.Query(query, postID)
	if err != nil {
		return categories
	}
	defer rows.Close()

	for rows.Next() {
		var category string
		if err := rows.Scan(&category); err == nil {
			categories = append(categories, category)
		}
	}

	return categories
}

// getPostLikesDislikes retrieves likes and dislikes count for a post
func (h *Handler) getPostLikesDislikes(postID int) (int, int) {
	var likes, dislikes int

	query := "SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND is_like = 1"
	h.db.QueryRow(query, postID).Scan(&likes)

	query = "SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND is_like = 0"
	h.db.QueryRow(query, postID).Scan(&dislikes)

	return likes, dislikes
}
