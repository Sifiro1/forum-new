package handlers

import (
	"database/sql"
	"forum/internal/middleware"
	"forum/internal/models"
	"forum/internal/utils"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Handler holds the database connection and other dependencies
type Handler struct {
	db *sql.DB
}

// NewHandler creates a new handler instance
func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

// HomeHandler displays the home page with all posts
func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	log.Printf("HomeHandler: Request received")

	// Simple test response
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	html := `<!DOCTYPE html>
<html>
<head>
    <title>Forum</title>
</head>
<body>
    <h1>Welcome to Forum</h1>
    <p>Server is working!</p>
    <a href="/register">Register</a> | <a href="/login">Login</a>
</body>
</html>`

	_, err := w.Write([]byte(html))
	if err != nil {
		log.Printf("Error writing response: %v", err)
	}

	log.Printf("HomeHandler: Response sent successfully")
} // RegisterHandler handles user registration
func (h *Handler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("RegisterHandler called, method:", r.Method)
       if r.Method == "GET" {
	       tmpl := template.Must(template.New("register").Funcs(utils.TemplateFuncs()).ParseFiles("web/templates/register.html"))
	       if err := tmpl.Execute(w, nil); err != nil {
		       log.Printf("Register template error: %v", err)
		       http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	       }
	       return
       }

	if r.Method == "POST" {
		email := r.FormValue("email")
		username := r.FormValue("username")
		password := r.FormValue("password")

		// Validate input
		if email == "" || username == "" || password == "" {
			http.Error(w, "All fields are required", http.StatusBadRequest)
			return
		}

		// Check if email or username already exists
		if h.userExists(email, username) {
			http.Error(w, "Email or username already exists", http.StatusBadRequest)
			return
		}

		// Hash password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Failed to hash password", http.StatusInternalServerError)
			return
		}

		// Insert user into database
	       log.Printf("Attempting to create user: Email=%s, Username=%s", email, username)
	       query := "INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)"
	       _, err = h.db.Exec(query, email, username, string(hashedPassword))
	       if err != nil {
		       log.Printf("Failed to create user: %v\nQuery: %s\nEmail: %s, Username: %s", err, query, email, username)
		       http.Error(w, "Failed to create user", http.StatusInternalServerError)
		       return
	       }
	       log.Printf("User created successfully: Email=%s, Username=%s", email, username)

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

// LoginHandler handles user login
func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
       if r.Method == "GET" {
	       tmpl := template.Must(template.New("login").Funcs(utils.TemplateFuncs()).ParseFiles("web/templates/login.html"))
	       if err := tmpl.Execute(w, nil); err != nil {
		       log.Printf("Login template error: %v", err)
		       http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	       }
	       return
       }

	if r.Method == "POST" {
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Get user from database
		var user models.User
		query := "SELECT id, email, username, password_hash FROM users WHERE email = ?"
		err := h.db.QueryRow(query, email).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash)
		if err != nil {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}

		// Check password
		err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
		if err != nil {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}

		// Create session
		sessionID := uuid.New().String()
		expiresAt := time.Now().Add(24 * time.Hour) // 24 hours

		query = "INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)"
		_, err = h.db.Exec(query, sessionID, user.ID, expiresAt)
		if err != nil {
			http.Error(w, "Failed to create session", http.StatusInternalServerError)
			return
		}

		// Set session cookie
		cookie := &http.Cookie{
			Name:     "session_id",
			Value:    sessionID,
			Expires:  expiresAt,
			HttpOnly: true,
			Path:     "/",
		}
		http.SetCookie(w, cookie)

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// LogoutHandler handles user logout
func (h *Handler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		// Delete session from database
		h.db.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)
	}

	// Clear session cookie
	cookie = &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Path:     "/",
	}
	http.SetCookie(w, cookie)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// CreatePostHandler handles post creation
func (h *Handler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		categories, err := h.getAllCategories()
		if err != nil {
			http.Error(w, "Failed to load categories", http.StatusInternalServerError)
			return
		}

		tmpl := template.Must(template.New("create_post").Funcs(utils.TemplateFuncs()).ParseFiles("web/templates/create_post.html"))
		tmpl.Execute(w, categories)
		return
	}

	if r.Method == "POST" {
		userID, err := middleware.GetUserIDFromSession(r, h.db)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		title := r.FormValue("title")
		content := r.FormValue("content")
		categoryIDs := r.Form["categories"]

		if title == "" || content == "" {
			http.Error(w, "Title and content are required", http.StatusBadRequest)
			return
		}

		// Insert post
		query := "INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)"
		result, err := h.db.Exec(query, userID, title, content)
		if err != nil {
			http.Error(w, "Failed to create post", http.StatusInternalServerError)
			return
		}

		postID, _ := result.LastInsertId()

		// Associate categories with post
		for _, categoryID := range categoryIDs {
			catID, _ := strconv.Atoi(categoryID)
			query = "INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)"
			h.db.Exec(query, postID, catID)
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// LikePostHandler handles post likes
func (h *Handler) LikePostHandler(w http.ResponseWriter, r *http.Request) {
	h.handlePostLikeDislike(w, r, true)
}

// DislikePostHandler handles post dislikes
func (h *Handler) DislikePostHandler(w http.ResponseWriter, r *http.Request) {
	h.handlePostLikeDislike(w, r, false)
}

func (h *Handler) handlePostLikeDislike(w http.ResponseWriter, r *http.Request, isLike bool) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	postIDStr := r.FormValue("post_id")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	// Check if user already liked/disliked this post
	var existingLike bool
	var exists bool
	query := "SELECT is_like FROM post_likes WHERE post_id = ? AND user_id = ?"
	err = h.db.QueryRow(query, postID, userID).Scan(&existingLike)
	if err == nil {
		exists = true
	}

	if exists {
		if existingLike == isLike {
			// Remove like/dislike
			query = "DELETE FROM post_likes WHERE post_id = ? AND user_id = ?"
			h.db.Exec(query, postID, userID)
		} else {
			// Update like/dislike
			query = "UPDATE post_likes SET is_like = ? WHERE post_id = ? AND user_id = ?"
			h.db.Exec(query, isLike, postID, userID)
		}
	} else {
		// Insert new like/dislike
		query = "INSERT INTO post_likes (post_id, user_id, is_like) VALUES (?, ?, ?)"
		h.db.Exec(query, postID, userID, isLike)
	}

	// Redirect back to the page
	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}

// Placeholder handlers for remaining functionality
func (h *Handler) CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if r.Method == "POST" {
		userID, err := middleware.GetUserIDFromSession(r, h.db)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		postIDStr := r.FormValue("post_id")
		content := r.FormValue("content")

		postID, err := strconv.Atoi(postIDStr)
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		if content == "" {
			http.Error(w, "Comment content cannot be empty", http.StatusBadRequest)
			return
		}

		// Insert comment
		query := "INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)"
		_, err = h.db.Exec(query, postID, userID, content)
		if err != nil {
			http.Error(w, "Failed to create comment", http.StatusInternalServerError)
			return
		}

		// Redirect back to the post
		referer := r.Header.Get("Referer")
		if referer == "" {
			referer = "/"
		}
		http.Redirect(w, r, referer, http.StatusSeeOther)
	}
}

func (h *Handler) LikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	h.handleCommentLikeDislike(w, r, true)
}

func (h *Handler) DislikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	h.handleCommentLikeDislike(w, r, false)
}

func (h *Handler) handleCommentLikeDislike(w http.ResponseWriter, r *http.Request, isLike bool) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	commentIDStr := r.FormValue("comment_id")
	commentID, err := strconv.Atoi(commentIDStr)
	if err != nil {
		http.Error(w, "Invalid comment ID", http.StatusBadRequest)
		return
	}

	// Check if user already liked/disliked this comment
	var existingLike bool
	var exists bool
	query := "SELECT is_like FROM comment_likes WHERE comment_id = ? AND user_id = ?"
	err = h.db.QueryRow(query, commentID, userID).Scan(&existingLike)
	if err == nil {
		exists = true
	}

	if exists {
		if existingLike == isLike {
			// Remove like/dislike
			query = "DELETE FROM comment_likes WHERE comment_id = ? AND user_id = ?"
			h.db.Exec(query, commentID, userID)
		} else {
			// Update like/dislike
			query = "UPDATE comment_likes SET is_like = ? WHERE comment_id = ? AND user_id = ?"
			h.db.Exec(query, isLike, commentID, userID)
		}
	} else {
		// Insert new like/dislike
		query = "INSERT INTO comment_likes (comment_id, user_id, is_like) VALUES (?, ?, ?)"
		h.db.Exec(query, commentID, userID, isLike)
	}

	// Redirect back to the page
	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/"
	}
	http.Redirect(w, r, referer, http.StatusSeeOther)
}

func (h *Handler) FilterByCategoryHandler(w http.ResponseWriter, r *http.Request) {
	categoryIDStr := r.URL.Query().Get("category")
	if categoryIDStr == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	categoryID, err := strconv.Atoi(categoryIDStr)
	if err != nil {
		http.Error(w, "Invalid category ID", http.StatusBadRequest)
		return
	}

	posts, err := h.getPostsByCategory(categoryID)
	if err != nil {
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}

	categories, err := h.getAllCategories()
	if err != nil {
		http.Error(w, "Failed to load categories", http.StatusInternalServerError)
		return
	}

	// Check if user is logged in
	userID, _ := middleware.GetUserIDFromSession(r, h.db)
	isLoggedIn := userID > 0

	data := struct {
		Posts      []models.Post
		Categories []models.Category
		IsLoggedIn bool
		Filter     string
	}{
		Posts:      posts,
		Categories: categories,
		IsLoggedIn: isLoggedIn,
		Filter:     "category",
	}

	tmpl := template.Must(template.New("home").Funcs(utils.TemplateFuncs()).ParseFiles("web/templates/home.html"))
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
	}
}

func (h *Handler) MyPostsHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	posts, err := h.getPostsByUser(userID)
	if err != nil {
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}

	categories, err := h.getAllCategories()
	if err != nil {
		http.Error(w, "Failed to load categories", http.StatusInternalServerError)
		return
	}

	data := struct {
		Posts      []models.Post
		Categories []models.Category
		IsLoggedIn bool
		Filter     string
	}{
		Posts:      posts,
		Categories: categories,
		IsLoggedIn: true,
		Filter:     "my-posts",
	}

	tmpl := template.Must(template.New("home").Funcs(utils.TemplateFuncs()).ParseFiles("web/templates/home.html"))
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
	}
}

func (h *Handler) LikedPostsHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	posts, err := h.getLikedPostsByUser(userID)
	if err != nil {
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}

	categories, err := h.getAllCategories()
	if err != nil {
		http.Error(w, "Failed to load categories", http.StatusInternalServerError)
		return
	}

	data := struct {
		Posts      []models.Post
		Categories []models.Category
		IsLoggedIn bool
		Filter     string
	}{
		Posts:      posts,
		Categories: categories,
		IsLoggedIn: true,
		Filter:     "liked-posts",
	}

	tmpl := template.Must(template.New("home").Funcs(utils.TemplateFuncs()).ParseFiles("web/templates/home.html"))
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
	}
}

// Helper functions
func (h *Handler) userExists(email, username string) bool {
	var count int
	query := "SELECT COUNT(*) FROM users WHERE email = ? OR username = ?"
	h.db.QueryRow(query, email, username).Scan(&count)
	return count > 0
}

func (h *Handler) getAllPosts() ([]models.Post, error) {
	query := `
		SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		ORDER BY p.created_at DESC
	`

	rows, err := h.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content, &post.CreatedAt)
		if err != nil {
			return nil, err
		}

		// Get categories for this post
		post.Categories = h.getPostCategories(post.ID)

		// Get likes and dislikes
		post.Likes, post.Dislikes = h.getPostLikesDislikes(post.ID)

		posts = append(posts, post)
	}

	return posts, nil
}

func (h *Handler) getAllCategories() ([]models.Category, error) {
	query := "SELECT id, name, description FROM categories ORDER BY name"
	rows, err := h.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		err := rows.Scan(&category.ID, &category.Name, &category.Description)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	return categories, nil
}

func (h *Handler) getPostCategories(postID int) []string {
	query := `
		SELECT c.name
		FROM categories c
		JOIN post_categories pc ON c.id = pc.category_id
		WHERE pc.post_id = ?
	`

	rows, err := h.db.Query(query, postID)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var name string
		rows.Scan(&name)
		categories = append(categories, name)
	}

	return categories
}

func (h *Handler) getPostLikesDislikes(postID int) (int, int) {
	var likes, dislikes int

	query := "SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND is_like = 1"
	h.db.QueryRow(query, postID).Scan(&likes)

	query = "SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND is_like = 0"
	h.db.QueryRow(query, postID).Scan(&dislikes)

	return likes, dislikes
}

func (h *Handler) getPostsByCategory(categoryID int) ([]models.Post, error) {
	query := `
		SELECT DISTINCT p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN post_categories pc ON p.id = pc.post_id
		WHERE pc.category_id = ?
		ORDER BY p.created_at DESC
	`

	rows, err := h.db.Query(query, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content, &post.CreatedAt)
		if err != nil {
			return nil, err
		}

		// Get categories for this post
		post.Categories = h.getPostCategories(post.ID)

		// Get likes and dislikes
		post.Likes, post.Dislikes = h.getPostLikesDislikes(post.ID)

		posts = append(posts, post)
	}

	return posts, nil
}

func (h *Handler) getPostsByUser(userID int) ([]models.Post, error) {
	query := `
		SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.user_id = ?
		ORDER BY p.created_at DESC
	`

	rows, err := h.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content, &post.CreatedAt)
		if err != nil {
			return nil, err
		}

		// Get categories for this post
		post.Categories = h.getPostCategories(post.ID)

		// Get likes and dislikes
		post.Likes, post.Dislikes = h.getPostLikesDislikes(post.ID)

		posts = append(posts, post)
	}

	return posts, nil
}

func (h *Handler) getLikedPostsByUser(userID int) ([]models.Post, error) {
	query := `
		SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		JOIN post_likes pl ON p.id = pl.post_id
		WHERE pl.user_id = ? AND pl.is_like = 1
		ORDER BY p.created_at DESC
	`

	rows, err := h.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content, &post.CreatedAt)
		if err != nil {
			return nil, err
		}

		// Get categories for this post
		post.Categories = h.getPostCategories(post.ID)

		// Get likes and dislikes
		post.Likes, post.Dislikes = h.getPostLikesDislikes(post.ID)

		posts = append(posts, post)
	}

	return posts, nil
}
