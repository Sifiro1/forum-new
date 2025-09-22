package handlers

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"

	"forum/internal/database"
	"forum/internal/middleware"
	"forum/internal/models"
	"forum/internal/utils"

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

// RegisterHandler handles user registration (DEBUG VERSION)
func (h *Handler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("=== REGISTER HANDLER DEBUG ===")
	log.Printf("Method: %s", r.Method)
	log.Printf("URL: %s", r.URL.String())

	if r.Method == "GET" {
		log.Println("Serving GET request - showing register form")
		tmpl := template.Must(template.New("register").Funcs(utils.TemplateFuncs()).ParseFiles("templates/register.html"))
		if err := tmpl.Execute(w, nil); err != nil {
			log.Printf("Register template error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
		return
	}

	if r.Method == "POST" {
		log.Println("Processing POST request")

		// Parse form
		if err := r.ParseForm(); err != nil {
			log.Printf("ERROR: Failed to parse form: %v", err)
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		email := strings.TrimSpace(r.FormValue("email"))
		username := strings.TrimSpace(r.FormValue("username"))
		password := r.FormValue("password")

		log.Printf("Form data - Email: '%s', Username: '%s', Password length: %d", email, username, len(password))

		// Validate input
		if email == "" || username == "" || password == "" {
			log.Println("ERROR: Missing required fields")
			http.Error(w, "All fields are required", http.StatusBadRequest)
			return
		}

		if len(password) < 6 {
			log.Println("ERROR: Password too short")
			http.Error(w, "Password must be at least 6 characters long", http.StatusBadRequest)
			return
		}

		// Check if email or username already exists
		log.Println("Checking if user already exists...")
		exists := h.userExists(email, username)
		log.Printf("User exists check result: %v", exists)

		if exists {
			log.Printf("ERROR: User already exists: email=%s, username=%s", email, username)
			http.Error(w, "Email or username already exists", http.StatusBadRequest)
			return
		}

		// Hash password
		log.Println("Hashing password...")
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			log.Printf("ERROR: Failed to hash password: %v", err)
			http.Error(w, "Failed to hash password", http.StatusInternalServerError)
			return
		}
		log.Printf("Password hashed successfully (length: %d)", len(hashedPassword))

		// Test database connection
		log.Println("Testing database connection...")
		err = h.db.Ping()
		if err != nil {
			log.Printf("ERROR: Database connection failed: %v", err)
			http.Error(w, "Database connection error", http.StatusInternalServerError)
			return
		}
		log.Println("Database connection OK")

		// Insert user into database
		log.Printf("Attempting to create user: Email=%s, Username=%s", email, username)
		query := "INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)"
		log.Printf("SQL Query: %s", query)
		log.Printf("SQL Params: email='%s', username='%s', password_hash length=%d", email, username, len(hashedPassword))

		result, err := h.db.Exec(query, email, username, string(hashedPassword))
		if err != nil {
			log.Printf("!!! DATABASE ERROR: %v", err)
			log.Printf("Error type: %T", err)
			log.Printf("Error string: %s", err.Error())

			// Check for specific SQLite errors
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				log.Println("SQLite UNIQUE constraint error detected")
				http.Error(w, "Email or username already exists", http.StatusBadRequest)
			} else if strings.Contains(err.Error(), "no such table") {
				log.Println("SQLite table not found error detected")
				http.Error(w, "Database table error - please restart server", http.StatusInternalServerError)
			} else {
				http.Error(w, fmt.Sprintf("Failed to create user: %s", err.Error()), http.StatusInternalServerError)
			}
			return
		}

		// Verify the insert actually happened
		rowsAffected, err := result.RowsAffected()
		if err != nil {
			log.Printf("WARNING: Could not get rows affected: %v", err)
		}
		log.Printf("Rows affected: %d", rowsAffected)

		if rowsAffected == 0 {
			log.Println("WARNING: No rows affected when creating user")
			http.Error(w, "Failed to create user - no rows affected", http.StatusInternalServerError)
			return
		}

		// Verify user was actually created
		log.Println("Verifying user creation...")
		var count int
		checkQuery := "SELECT COUNT(*) FROM users WHERE email = ?"
		err = h.db.QueryRow(checkQuery, email).Scan(&count)
		if err != nil {
			log.Printf("ERROR: Could not verify user creation: %v", err)
		} else {
			log.Printf("User verification - count for email %s: %d", email, count)
		}

		log.Printf("SUCCESS: User created successfully: Email=%s, Username=%s", email, username)

		// Redirect to login with success message
		http.Redirect(w, r, "/login?success=1", http.StatusSeeOther)
	}

	log.Println("Method not allowed")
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

// HomeHandler handles the home page
func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	// Get all posts for the home page
	// For now, we'll display a simple home page template
	tmpl := template.Must(template.New("home.html").Funcs(utils.TemplateFuncs()).ParseFiles("templates/home.html"))

	// Check if user is logged in and get user data
	var user *models.User
	var isLoggedIn bool
	if userID, err := middleware.GetUserIDFromSession(r, h.db); err == nil {
		user, _ = database.GetUserByID(h.db, userID)
		isLoggedIn = true
	}

	// Create data for the template
	data := struct {
		Title      string
		Posts      []models.Post
		Categories []models.Category
		IsLoggedIn bool
		User       *models.User
	}{
		Title:      "Forum Home",
		Posts:      []models.Post{},     // Empty for now
		Categories: []models.Category{}, // Empty for now
		IsLoggedIn: isLoggedIn,
		User:       user,
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Home template error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
} // LoginHandler handles user login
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
			log.Printf("Login template error: %v", err)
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

		// Найдём пользователя по email
		var id int
		var username string
		var hashedPassword string
		query := "SELECT id, username, password_hash FROM users WHERE email = ?"
		err := h.db.QueryRow(query, email).Scan(&id, &username, &hashedPassword)
		if err == sql.ErrNoRows {
			http.Redirect(w, r, "/login?error=Invalid credentials", http.StatusSeeOther)
			return
		} else if err != nil {
			log.Printf("DB error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Сравнение пароля
		err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
		if err != nil {
			http.Redirect(w, r, "/login?error=Invalid credentials", http.StatusSeeOther)
			return
		}

		// Создаем сессию
		if err := middleware.CreateSession(w, h.db, id); err != nil {
			log.Printf("Ошибка при создании сессии: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// TODO: Сохраняем userID в сессии (через cookie)
		// Сейчас для упрощения можно редиректнуть на профиль
		http.Redirect(w, r, fmt.Sprintf("/profile/%s", username), http.StatusSeeOther)
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// LogoutHandler handles user logout
func (h *Handler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		// удаляем сессию из БД
		h.db.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)

		// очищаем cookie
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

// CreatePostHandler handles post creation
func (h *Handler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		// Check if user is logged in and get user data
		var user *models.User
		if userID, err := middleware.GetUserIDFromSession(r, h.db); err == nil {
			user, _ = database.GetUserByID(h.db, userID)
		} else {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		data := struct {
			User       *models.User
			IsLoggedIn bool
			Flash      string
			FlashClass string
		}{
			User:       user,
			IsLoggedIn: user != nil,
		}

		tmpl := template.Must(template.New("create_post").Funcs(utils.TemplateFuncs()).ParseFiles("templates/create_post.html"))
		if err := tmpl.Execute(w, data); err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
		}
		return
	}

	// POST handling not implemented yet
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// LikePostHandler handles post likes
func (h *Handler) LikePostHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// DislikePostHandler handles post dislikes
func (h *Handler) DislikePostHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// CreateCommentHandler handles comment creation
func (h *Handler) CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// LikeCommentHandler handles comment likes
func (h *Handler) LikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// DislikeCommentHandler handles comment dislikes
func (h *Handler) DislikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// FilterByCategoryHandler handles category filtering
func (h *Handler) FilterByCategoryHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// MyPostsHandler handles showing user's own posts
func (h *Handler) MyPostsHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}

// LikedPostsHandler handles showing user's liked posts
func (h *Handler) LikedPostsHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not implemented", http.StatusNotImplemented)
}
