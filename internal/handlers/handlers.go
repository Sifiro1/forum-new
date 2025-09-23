package handlers

import (
	"database/sql"
	"fmt"
	"forum/internal/database"
	"forum/internal/middleware"
	"forum/internal/models"
	"forum/internal/utils"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// Handler holds the database connection and provides HTTP handlers
type Handler struct {
	db *sql.DB
}

// NewHandler creates a new handler instance with database connection
func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

// RegisterHandler handles user registration
func (h *Handler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl := template.Must(template.New("register").Funcs(utils.TemplateFuncs()).ParseFiles("templates/register.html"))
		if err := tmpl.Execute(w, nil); err != nil {
			log.Printf("Register template error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
		return
	}
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		email := strings.TrimSpace(r.FormValue("email"))
		username := strings.TrimSpace(r.FormValue("username"))
		password := r.FormValue("password")
		if email == "" || username == "" || password == "" {
			http.Error(w, "All fields are required", http.StatusBadRequest)
			return
		}
		if len(password) < 6 {
			http.Error(w, "Password must be at least 6 characters long", http.StatusBadRequest)
			return
		}
		if h.userExists(email, username) {
			http.Error(w, "Email or username already exists", http.StatusBadRequest)
			return
		}
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Failed to hash password", http.StatusInternalServerError)
			return
		}
		_, err = h.db.Exec("INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)", email, username, string(hashedPassword))
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				http.Error(w, "Email or username already exists", http.StatusBadRequest)
			} else {
				http.Error(w, "Failed to create user", http.StatusInternalServerError)
			}
			return
		}
		http.Redirect(w, r, "/login?success=Registration successful", http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// userExists checks if a user with given email or username already exists
func (h *Handler) userExists(email, username string) bool {
	var count int
	query := "SELECT COUNT(*) FROM users WHERE email = ? OR username = ?"
	err := h.db.QueryRow(query, email, username).Scan(&count)
	if err != nil {
		log.Printf("Error checking user existence: %v", err)
		return false
	}
	return count > 0
}

// LoginHandler handles user login
func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl := template.Must(template.New("login").Funcs(utils.TemplateFuncs()).ParseFiles("templates/login.html"))
		data := struct {
			Error   string
			Success string
		}{
			Error:   r.URL.Query().Get("error"),
			Success: r.URL.Query().Get("success"),
		}
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
		return
	}
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		email := strings.TrimSpace(r.FormValue("email"))
		password := r.FormValue("password")
		if email == "" || password == "" {
			http.Redirect(w, r, "/login?error=All fields are required", http.StatusSeeOther)
			return
		}
		var id int
		var username string
		var hashedPassword string
		query := "SELECT id, username, password_hash FROM users WHERE email = ?"
		err := h.db.QueryRow(query, email).Scan(&id, &username, &hashedPassword)
		if err == sql.ErrNoRows {
			http.Redirect(w, r, "/login?error=Invalid credentials", http.StatusSeeOther)
			return
		} else if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password)); err != nil {
			http.Redirect(w, r, "/login?error=Invalid credentials", http.StatusSeeOther)
			return
		}
		if err := middleware.CreateSession(w, h.db, id); err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/profile/%s", username), http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// LogoutHandler handles user logout
func (h *Handler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		h.db.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)
		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    "",
			Path:     "/",
			Expires:  time.Unix(0, 0),
			MaxAge:   -1,
			HttpOnly: true,
		})
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// HomeHandler handles the home page
func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	posts, err := h.getAllPosts()
	if err != nil {
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}
	categories, err := h.getAllCategories()
	if err != nil {
		http.Error(w, "Failed to load categories", http.StatusInternalServerError)
		return
	}
	var user *models.User
	var isLoggedIn bool
	if userID, err := middleware.GetUserIDFromSession(r, h.db); err == nil {
		user, _ = database.GetUserByID(h.db, userID)
		isLoggedIn = true
	}
	data := struct {
		Title      string
		Posts      []models.Post
		Categories []models.Category
		IsLoggedIn bool
		User       *models.User
	}{
		Title:      "Forum Home",
		Posts:      posts,
		Categories: categories,
		IsLoggedIn: isLoggedIn,
		User:       user,
	}
	tmpl := template.Must(template.New("home").Funcs(utils.TemplateFuncs()).ParseFiles("templates/home.html"))
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// CreatePostHandler handles post creation
func (h *Handler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	categories, err := h.getAllCategories()
	if err != nil {
		http.Error(w, "Failed to load categories", http.StatusInternalServerError)
		return
	}
	user, err := database.GetUserByID(h.db, userID)
	if err != nil {
		http.Error(w, "Failed to load user", http.StatusInternalServerError)
		return
	}
	if r.Method == http.MethodGet {
		data := struct {
			User       *models.User
			Categories []models.Category
			Flash      string
			FlashClass string
		}{
			User:       user,
			Categories: categories,
		}
		tmpl := template.Must(template.New("create_post").Funcs(utils.TemplateFuncs()).ParseFiles("templates/create_post.html"))
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
		}
		return
	}
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}
		title := r.FormValue("title")
		content := r.FormValue("content")
		categoryIDs := r.Form["categories"]
		valid, msg := utils.ValidatePostData(title, content)
		if !valid {
			data := struct {
				User       *models.User
				Categories []models.Category
				Flash      string
				FlashClass string
			}{
				User:       user,
				Categories: categories,
				Flash:      msg,
				FlashClass: "error",
			}
			tmpl := template.Must(template.New("create_post").Funcs(utils.TemplateFuncs()).ParseFiles("templates/create_post.html"))
			tmpl.Execute(w, data)
			return
		}
		tx, err := h.db.Begin()
		if err != nil {
			http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()
		result, err := tx.Exec("INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)", userID, title, content)
		if err != nil {
			http.Error(w, "Failed to create post", http.StatusInternalServerError)
			return
		}
		postID, err := result.LastInsertId()
		if err != nil {
			http.Error(w, "Failed to retrieve post ID", http.StatusInternalServerError)
			return
		}
		for _, catIDStr := range categoryIDs {
			catID, err := strconv.Atoi(catIDStr)
			if err != nil {
				http.Error(w, "Invalid category ID", http.StatusBadRequest)
				return
			}
			_, err = tx.Exec("INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)", postID, catID)
			if err != nil {
				http.Error(w, "Failed to associate category", http.StatusInternalServerError)
				return
			}
		}
		if err := tx.Commit(); err != nil {
			http.Error(w, "Failed to save post", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/post/"+strconv.FormatInt(postID, 10), http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// LikePostHandler handles post likes
func (h *Handler) LikePostHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if r.Method == http.MethodPost {
		postIDStr := r.FormValue("post_id")
		postID, err := strconv.Atoi(postIDStr)
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}
		tx, err := h.db.Begin()
		if err != nil {
			http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()
		_, err = tx.Exec("DELETE FROM post_likes WHERE post_id = ? AND user_id = ?", postID, userID)
		if err != nil {
			http.Error(w, "Failed to update like", http.StatusInternalServerError)
			return
		}
		_, err = tx.Exec("INSERT INTO post_likes (post_id, user_id, is_like) VALUES (?, ?, ?)", postID, userID, true)
		if err != nil {
			http.Error(w, "Failed to add like", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(); err != nil {
			http.Error(w, "Failed to save like", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/post/"+postIDStr, http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// DislikePostHandler handles post dislikes
func (h *Handler) DislikePostHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if r.Method == http.MethodPost {
		postIDStr := r.FormValue("post_id")
		postID, err := strconv.Atoi(postIDStr)
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}
		tx, err := h.db.Begin()
		if err != nil {
			http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()
		_, err = tx.Exec("DELETE FROM post_likes WHERE post_id = ? AND user_id = ?", postID, userID)
		if err != nil {
			http.Error(w, "Failed to update dislike", http.StatusInternalServerError)
			return
		}
		_, err = tx.Exec("INSERT INTO post_likes (post_id, user_id, is_like) VALUES (?, ?, ?)", postID, userID, false)
		if err != nil {
			http.Error(w, "Failed to add dislike", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(); err != nil {
			http.Error(w, "Failed to save dislike", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/post/"+postIDStr, http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// CreateCommentHandler handles comment creation
func (h *Handler) CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}
		postIDStr := r.FormValue("post_id")
		content := r.FormValue("content")
		postID, err := strconv.Atoi(postIDStr)
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}
		valid, msg := utils.ValidateCommentData(content)
		if !valid {
			http.Redirect(w, r, "/post/"+postIDStr+"?error="+msg, http.StatusSeeOther)
			return
		}
		_, err = h.db.Exec("INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)", postID, userID, content)
		if err != nil {
			http.Error(w, "Failed to create comment", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/post/"+postIDStr, http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// LikeCommentHandler handles comment likes
func (h *Handler) LikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if r.Method == http.MethodPost {
		commentIDStr := r.FormValue("comment_id")
		commentID, err := strconv.Atoi(commentIDStr)
		if err != nil {
			http.Error(w, "Invalid comment ID", http.StatusBadRequest)
			return
		}
		var postID int
		err = h.db.QueryRow("SELECT post_id FROM comments WHERE id = ?", commentID).Scan(&postID)
		if err != nil {
			http.Error(w, "Comment not found", http.StatusNotFound)
			return
		}
		tx, err := h.db.Begin()
		if err != nil {
			http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()
		_, err = tx.Exec("DELETE FROM comment_likes WHERE comment_id = ? AND user_id = ?", commentID, userID)
		if err != nil {
			http.Error(w, "Failed to update like", http.StatusInternalServerError)
			return
		}
		_, err = tx.Exec("INSERT INTO comment_likes (comment_id, user_id, is_like) VALUES (?, ?, ?)", commentID, userID, true)
		if err != nil {
			http.Error(w, "Failed to add like", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(); err != nil {
			http.Error(w, "Failed to save like", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/post/"+strconv.Itoa(postID), http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// DislikeCommentHandler handles comment dislikes
func (h *Handler) DislikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if r.Method == http.MethodPost {
		commentIDStr := r.FormValue("comment_id")
		commentID, err := strconv.Atoi(commentIDStr)
		if err != nil {
			http.Error(w, "Invalid comment ID", http.StatusBadRequest)
			return
		}
		var postID int
		err = h.db.QueryRow("SELECT post_id FROM comments WHERE id = ?", commentID).Scan(&postID)
		if err != nil {
			http.Error(w, "Comment not found", http.StatusNotFound)
			return
		}
		tx, err := h.db.Begin()
		if err != nil {
			http.Error(w, "Failed to start transaction", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback()
		_, err = tx.Exec("DELETE FROM comment_likes WHERE comment_id = ? AND user_id = ?", commentID, userID)
		if err != nil {
			http.Error(w, "Failed to update dislike", http.StatusInternalServerError)
			return
		}
		_, err = tx.Exec("INSERT INTO comment_likes (comment_id, user_id, is_like) VALUES (?, ?, ?)", commentID, userID, false)
		if err != nil {
			http.Error(w, "Failed to add dislike", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(); err != nil {
			http.Error(w, "Failed to save dislike", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/post/"+strconv.Itoa(postID), http.StatusSeeOther)
		return
	}
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// FilterByCategoryHandler handles category filtering
func (h *Handler) FilterByCategoryHandler(w http.ResponseWriter, r *http.Request) {
	categoryIDStr := r.URL.Query().Get("category_id")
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
	var user *models.User
	var isLoggedIn bool
	if userID, err := middleware.GetUserIDFromSession(r, h.db); err == nil {
		user, _ = database.GetUserByID(h.db, userID)
		isLoggedIn = true
	}
	data := struct {
		Title      string
		Posts      []models.Post
		Categories []models.Category
		IsLoggedIn bool
		User       *models.User
	}{
		Title:      "Posts in Category",
		Posts:      posts,
		Categories: categories,
		IsLoggedIn: isLoggedIn,
		User:       user,
	}
	tmpl := template.Must(template.New("home").Funcs(utils.TemplateFuncs()).ParseFiles("templates/home.html"))
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// MyPostsHandler handles showing user's own posts
func (h *Handler) MyPostsHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	posts, err := database.GetPostsByUserID(h.db, userID)
	if err != nil {
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}
	user, err := database.GetUserByID(h.db, userID)
	if err != nil {
		http.Error(w, "Failed to load user", http.StatusInternalServerError)
		return
	}
	categories, err := h.getAllCategories()
	if err != nil {
		http.Error(w, "Failed to load categories", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title      string
		Posts      []models.Post
		Categories []models.Category
		IsLoggedIn bool
		User       *models.User
	}{
		Title:      "My Posts",
		Posts:      posts,
		Categories: categories,
		IsLoggedIn: true,
		User:       user,
	}
	tmpl := template.Must(template.New("home").Funcs(utils.TemplateFuncs()).ParseFiles("templates/home.html"))
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// LikedPostsHandler handles showing user's liked posts
func (h *Handler) LikedPostsHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	posts, err := h.getLikedPosts(userID)
	if err != nil {
		http.Error(w, "Failed to load liked posts", http.StatusInternalServerError)
		return
	}
	user, err := database.GetUserByID(h.db, userID)
	if err != nil {
		http.Error(w, "Failed to load user", http.StatusInternalServerError)
		return
	}
	categories, err := h.getAllCategories()
	if err != nil {
		http.Error(w, "Failed to load categories", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title      string
		Posts      []models.Post
		Categories []models.Category
		IsLoggedIn bool
		User       *models.User
	}{
		Title:      "Liked Posts",
		Posts:      posts,
		Categories: categories,
		IsLoggedIn: true,
		User:       user,
	}
	tmpl := template.Must(template.New("home").Funcs(utils.TemplateFuncs()).ParseFiles("templates/home.html"))
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// getAllPosts retrieves all posts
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
		if err := rows.Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content, &post.CreatedAt); err != nil {
			return nil, err
		}
		post.Categories = h.getPostCategories(post.ID)
		post.Likes, post.Dislikes = h.getPostLikesDislikes(post.ID)
		posts = append(posts, post)
	}
	return posts, nil
}

// getPostsByCategory retrieves posts for a specific category
func (h *Handler) getPostsByCategory(categoryID int) ([]models.Post, error) {
	query := `
        SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at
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
		if err := rows.Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content, &post.CreatedAt); err != nil {
			return nil, err
		}
		post.Categories = h.getPostCategories(post.ID)
		post.Likes, post.Dislikes = h.getPostLikesDislikes(post.ID)
		posts = append(posts, post)
	}
	return posts, nil
}

// getLikedPosts retrieves posts liked by a user
func (h *Handler) getLikedPosts(userID int) ([]models.Post, error) {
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
		if err := rows.Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content, &post.CreatedAt); err != nil {
			return nil, err
		}
		post.Categories = h.getPostCategories(post.ID)
		post.Likes, post.Dislikes = h.getPostLikesDislikes(post.ID)
		posts = append(posts, post)
	}
	return posts, nil
}

// getAllCategories retrieves all available categories
func (h *Handler) getAllCategories() ([]models.Category, error) {
	query := "SELECT id, name, description, created_at FROM categories ORDER BY name"
	rows, err := h.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var categories []models.Category
	for rows.Next() {
		var cat models.Category
		if err := rows.Scan(&cat.ID, &cat.Name, &cat.Description, &cat.CreatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}
	return categories, nil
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
