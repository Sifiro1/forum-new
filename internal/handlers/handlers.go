package handlers

import (
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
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

// renderError404 renders a 404 error page
func (h *Handler) renderError404(w http.ResponseWriter, r *http.Request) {
	// Set headers BEFORE WriteHeader
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusNotFound)

	// Try to get user info for navigation
	var user *models.User
	var isLoggedIn bool

	if userID, err := middleware.GetUserIDFromSession(r, h.db); err == nil {
		if u, err := database.GetUserByID(h.db, userID); err == nil {
			user = u
			isLoggedIn = true
		}
	}

	data := struct {
		User       *models.User
		IsLoggedIn bool
	}{
		User:       user,
		IsLoggedIn: isLoggedIn,
	}

	tmpl, err := template.New("404").ParseFiles("templates/404.html")
	if err != nil {
		// Fallback to simple HTML if template is missing
		w.Write([]byte(`<!DOCTYPE html><html><head><title>404 - Page Not Found</title></head><body style="font-family: Arial, sans-serif; text-align: center; margin-top: 100px;"><h1>404 - Page Not Found</h1><p>The page you're looking for doesn't exist.</p><a href="/" style="color: #3b82f6; text-decoration: none;">← Back to Home</a></body></html>`))
		return
	}

	if err := tmpl.ExecuteTemplate(w, "404", data); err != nil {
		// Fallback if template execution fails
		w.Write([]byte(`<!DOCTYPE html><html><head><title>404 - Page Not Found</title></head><body style="font-family: Arial, sans-serif; text-align: center; margin-top: 100px;"><h1>404 - Page Not Found</h1><p>The page you're looking for doesn't exist.</p><a href="/" style="color: #3b82f6; text-decoration: none;">← Back to Home</a></body></html>`))
	}
}

// Handle404 is a public method to handle 404 errors
func (h *Handler) Handle404(w http.ResponseWriter, r *http.Request) {
	h.renderError404(w, r)
}

// Handle400 is a public method to handle 400 errors
func (h *Handler) Handle400(w http.ResponseWriter, r *http.Request, message string) {
	h.renderError400(w, r, message)
}

// renderError400 renders a 400 error page
func (h *Handler) renderError400(w http.ResponseWriter, r *http.Request, message string) {
	// Set headers BEFORE WriteHeader
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusBadRequest)

	// Try to get user info for navigation
	var user *models.User
	var isLoggedIn bool

	if userID, err := middleware.GetUserIDFromSession(r, h.db); err == nil {
		if u, err := database.GetUserByID(h.db, userID); err == nil {
			user = u
			isLoggedIn = true
		}
	}

	data := struct {
		User       *models.User
		IsLoggedIn bool
		Message    string
	}{
		User:       user,
		IsLoggedIn: isLoggedIn,
		Message:    message,
	}

	tmpl, err := template.New("400").ParseFiles("templates/400.html")
	if err != nil {
		// Fallback to simple HTML if template is missing
		w.Write([]byte(fmt.Sprintf(`<!DOCTYPE html><html><head><title>400 - Bad Request</title></head><body style="font-family: Arial, sans-serif; text-align: center; margin-top: 100px;"><h1>400 - Bad Request</h1><p>%s</p><a href="/" style="color: #3b82f6; text-decoration: none;">← Back to Home</a></body></html>`, message)))
		return
	}

	if err := tmpl.ExecuteTemplate(w, "400", data); err != nil {
		// Fallback if template execution fails
		w.Write([]byte(fmt.Sprintf(`<!DOCTYPE html><html><head><title>400 - Bad Request</title></head><body style="font-family: Arial, sans-serif; text-align: center; margin-top: 100px;"><h1>400 - Bad Request</h1><p>%s</p><a href="/" style="color: #3b82f6; text-decoration: none;">← Back to Home</a></body></html>`, message)))
	}
}

// renderError500 renders a 500 error page
func (h *Handler) renderError500(w http.ResponseWriter, r *http.Request, err error) {
	// Log the actual error for developers
	log.Printf("Internal server error: %v", err)

	// Check if connection is still alive by checking if we can write headers
	select {
	case <-r.Context().Done():
		// Request context is done, connection likely closed
		return
	default:
		// Continue with error response
	}

	// Set headers before status
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusInternalServerError)
	var user *models.User
	var isLoggedIn bool

	if userID, err := middleware.GetUserIDFromSession(r, h.db); err == nil {
		if u, err := database.GetUserByID(h.db, userID); err == nil {
			user = u
			isLoggedIn = true
		}
	}

	data := struct {
		User       *models.User
		IsLoggedIn bool
	}{
		User:       user,
		IsLoggedIn: isLoggedIn,
	}

	tmpl, err := template.New("500").ParseFiles("templates/500.html")
	if err != nil {
		// Fallback to simple HTML if template is missing
		w.Write([]byte(`<!DOCTYPE html><html><head><title>500 - Server Error</title></head><body style="font-family: Arial, sans-serif; text-align: center; margin-top: 100px;"><h1>500 - Something Went Wrong</h1><p>We're experiencing technical difficulties. Please try again later.</p><a href="/" style="color: #3b82f6; text-decoration: none;">← Back to Home</a></body></html>`))
		return
	}

	// Safely execute template - ignore errors as connection might be broken
	tmpl.ExecuteTemplate(w, "500", data)
}

// RegisterHandler handles user registration
func (h *Handler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl, err := template.New("register").Funcs(utils.TemplateFuncs()).ParseFiles("templates/register.html")
		if err != nil {
			h.renderError500(w, r, fmt.Errorf("failed to parse register template: %v", err))
			return
		}

		data := struct {
			EmailError    string
			UsernameError string
			PasswordError string
			Email         string
			Username      string
			Flash         string
			FlashClass    string
		}{}

		if err := tmpl.Execute(w, data); err != nil {
			log.Printf("Register template error: %v", err)
			h.renderError500(w, r, fmt.Errorf("failed to execute register template: %v", err))
		}
		return
	}

	if r.Method == "POST" {
		// Parse form
		if err := r.ParseForm(); err != nil {
			log.Printf("ERROR: Failed to parse form: %v", err)
			h.renderError500(w, r, fmt.Errorf("failed to parse form: %v", err))
			return
		}

		email := strings.TrimSpace(r.FormValue("email"))
		username := strings.TrimSpace(r.FormValue("username"))
		password := r.FormValue("password")
		email = strings.ToLower(email)

		// Prepare error data structure
		data := struct {
			EmailError    string
			UsernameError string
			PasswordError string
			Email         string
			Username      string
			Flash         string
			FlashClass    string
		}{
			Email:    email,
			Username: username,
		}

		// Validate input with specific error messages
		hasErrors := false

		// Email validation
		if email == "" {
			log.Println("ERROR: Email field is empty")
			data.EmailError = "Please enter your email address."
			hasErrors = true
		} else if strings.Contains(email, " ") {
			log.Println("ERROR: Email contains spaces")
			data.EmailError = "Email address cannot contain spaces."
			hasErrors = true
		} else if hasCyrillic(email) {
			log.Println("ERROR: Email contains Cyrillic characters")
			data.EmailError = "Email address cannot contain Cyrillic characters. Please use Latin letters only."
			hasErrors = true
		} else if !strings.Contains(email, "@") {
			log.Println("ERROR: Email missing @ symbol")
			data.EmailError = "Email address must contain the '@' symbol (e.g. user@example.com)."
			hasErrors = true
		} else if len(email) > 254 {
			log.Println("ERROR: Email too long")
			data.EmailError = "Email address is too long (maximum 254 characters)."
			hasErrors = true
		} else if !isValidEmail(email) {
			log.Println("ERROR: Invalid email format")
			data.EmailError = "Please enter a valid email address (e.g. user@example.com)."
			hasErrors = true
		} else if !isAllowedEmailDomain(email) {
			log.Println("ERROR: Unknown email domain")
			data.EmailError = "Please use a known email provider: gmail.com, mail.ru, yahoo.com, hotmail.com, outlook.com, icloud.com, yandex.ru and others."
			hasErrors = true
		}

		// Username validation
		if username == "" {
			log.Println("ERROR: Username field is empty")
			data.UsernameError = "Please enter a username."
			hasErrors = true
		} else if len(username) < 3 {
			log.Println("ERROR: Username too short")
			data.UsernameError = "Username must be at least 3 characters long."
			hasErrors = true
		} else if len(username) > 20 {
			log.Println("ERROR: Username too long")
			data.UsernameError = "Username cannot exceed 20 characters."
			hasErrors = true
		} else if !isValidUsername(username) {
			log.Println("ERROR: Invalid username format")
			data.UsernameError = "Username can only contain letters, numbers, spaces, underscores, and hyphens."
			hasErrors = true
		}

		// Password validation
		if password == "" {
			log.Println("ERROR: Password field is empty")
			data.PasswordError = "Please enter a password."
			hasErrors = true
		} else if strings.Contains(password, " ") {
			log.Println("ERROR: Password contains spaces")
			data.PasswordError = "Password cannot contain spaces."
			hasErrors = true
		} else if len(password) < 8 { // Увеличил минимум до 8 для безопасности
			log.Println("ERROR: Password too short")
			data.PasswordError = "Password must be at least 8 characters long."
			hasErrors = true
		} else if len(password) > 72 { // bcrypt ограничение
			log.Println("ERROR: Password too long")
			data.PasswordError = "Password is too long (maximum 72 characters)."
			hasErrors = true
		}

		// Check if email or username already exists with specific messages
		if !hasErrors {
			log.Println("Checking if user already exists...")
			emailExists := h.emailExists(email)
			usernameExists := h.usernameExists(username)

			if emailExists {
				log.Printf("ERROR: Email already exists: %s", email)
				data.EmailError = "This email is already registered. Please use a different one."
				hasErrors = true
			}

			if usernameExists {
				log.Printf("ERROR: Username already exists: %s", username)
				data.UsernameError = "This username is already taken. Please choose a different one."
				hasErrors = true
			}
		}

		// If there are errors, show the form again with error messages
		if hasErrors {
			tmpl, err := template.New("register").Funcs(utils.TemplateFuncs()).ParseFiles("templates/register.html")
			if err != nil {
				h.renderError500(w, r, fmt.Errorf("failed to parse register template: %v", err))
				return
			}
			if err := tmpl.Execute(w, data); err != nil {
				log.Printf("Register template error: %v", err)
				h.renderError500(w, r, fmt.Errorf("failed to execute register template: %v", err))
			}
			return
		}

		// Hash password
		log.Println("Hashing password...")
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			log.Printf("ERROR: Failed to hash password: %v", err)
			h.renderError500(w, r, fmt.Errorf("failed to hash password: %v", err))
			return
		}
		log.Printf("Password hashed successfully (length: %d)", len(hashedPassword))

		// Test database connection
		log.Println("Testing database connection...")
		err = h.db.Ping()
		if err != nil {
			log.Printf("ERROR: Database connection failed: %v", err)
			h.renderError500(w, r, fmt.Errorf("failed to connect to database: %v", err))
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
				http.Error(w, "Email or username already exists", http.StatusConflict)
			} else if strings.Contains(err.Error(), "no such table") {
				log.Println("SQLite table not found error detected")
				h.renderError500(w, r, fmt.Errorf("database table not found: %v", err))
			} else {
				h.renderError500(w, r, fmt.Errorf("failed to create user: %s", err.Error()))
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
			h.renderError500(w, r, fmt.Errorf("failed to create user - no rows affected"))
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
		return
	}

	log.Println("Method not allowed")
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// emailExists checks if a user with given email already exists
func (h *Handler) emailExists(email string) bool {
	var count int
	query := "SELECT COUNT(*) FROM users WHERE email = ?"
	err := h.db.QueryRow(query, email).Scan(&count)
	if err != nil {
		log.Printf("Error checking email existence: %v", err)
		return false
	}
	return count > 0
}

// usernameExists checks if a user with given username already exists
func (h *Handler) usernameExists(username string) bool {
	var count int
	query := "SELECT COUNT(*) FROM users WHERE username = ?"
	err := h.db.QueryRow(query, username).Scan(&count)
	if err != nil {
		log.Printf("Error checking username existence: %v", err)
		return false
	}
	return count > 0
}

// HomeHandler handles the home page
func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	// Check if user is logged in and get user data
	var user *models.User
	var isLoggedIn bool
	if userID, err := middleware.GetUserIDFromSession(r, h.db); err == nil {
		user, _ = database.GetUserByID(h.db, userID)
		isLoggedIn = true
	}

	// Get all posts for the home page
	posts, err := database.GetAllPosts(h.db)
	if err != nil {
		log.Printf("Failed to get posts: %v", err)
		posts = []models.Post{} // Empty fallback
	}

	// Get all categories
	categories, err := database.GetAllCategories(h.db)
	if err != nil {
		log.Printf("Failed to get categories: %v", err)
		categories = []models.Category{} // Empty fallback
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
		Posts:      posts,
		Categories: categories,
		IsLoggedIn: isLoggedIn,
		User:       user,
	}

	tmpl, err := template.New("home.html").Funcs(utils.TemplateFuncs()).ParseFiles("templates/home.html")
	if err != nil {
		h.renderError500(w, r, fmt.Errorf("failed to parse home template: %v", err))
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		h.renderError500(w, r, fmt.Errorf("home template error: %v", err))
		return
	}
}

// LoginHandler handles user login
func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, err := template.New("login").Funcs(utils.TemplateFuncs()).ParseFiles("templates/login.html")
		if err != nil {
			h.renderError500(w, r, fmt.Errorf("failed to parse login template: %v", err))
			return
		}
		data := struct {
			Error   string
			Success string
		}{
			Error:   r.URL.Query().Get("error"),
			Success: r.URL.Query().Get("success"),
		}

		if err := tmpl.Execute(w, data); err != nil {
			log.Printf("Login template error: %v", err)
			h.renderError500(w, r, fmt.Errorf("failed to execute login template: %v", err))
		}
		return
	}

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			h.renderError500(w, r, fmt.Errorf("failed to parse form: %v", err))
			return
		}

		email := strings.TrimSpace(r.FormValue("email"))
		password := r.FormValue("password")

		if strings.Contains(email, " ") {
			http.Redirect(w, r, "/login?error=Email address cannot contain spaces.", http.StatusSeeOther)
			return
		}

		if strings.Contains(password, " ") {
			http.Redirect(w, r, "/login?error=Password cannot contain spaces.", http.StatusSeeOther)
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
			h.renderError500(w, r, fmt.Errorf("failed to query user by email: %v", err))
			return
		}

		// Сравнение пароля
		err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
		if err != nil {
			http.Redirect(w, r, "/login?error=Invalid credentials", http.StatusSeeOther)
			return
		}

		log.Printf("DEBUG: Attempting to create session for user %d (username: %s)", id, username)

		// Создаем сессию
		if err := middleware.CreateSession(w, h.db, id); err != nil {
			log.Printf("ERROR: Failed to create session for user %d: %v", id, err)
			h.renderError500(w, r, fmt.Errorf("failed to create session for user %d: %v", id, err))
			return
		} else {
			log.Printf("DEBUG: Successfully created session for user %d", id)
		}

		log.Printf("DEBUG: User %d logged in successfully, redirecting to home page", id)
		http.Redirect(w, r, "/", http.StatusSeeOther)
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

func (h *Handler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, err := database.GetUserByID(h.db, userID)
	if err != nil {
		log.Printf("Failed to get user by ID %d: %v", userID, err)
		h.renderError500(w, r, fmt.Errorf("failed to get user by ID %d: %v", userID, err))
		return
	}

	switch r.Method {
	case http.MethodGet:
		categories, err := database.GetAllCategories(h.db)
		if err != nil {
			h.renderError500(w, r, fmt.Errorf("failed to load categories: %v", err))
			return
		}

		data := struct {
			User         *models.User
			Categories   []models.Category
			IsLoggedIn   bool
			Flash        string
			FlashClass   string
			Title        string
			Content      string
			TitleError   string
			ContentError string
		}{
			User:       user,
			Categories: categories,
			IsLoggedIn: true,
			Title:      "",
			Content:    "",
		}

		tmpl, err := template.New("create_post").
			Funcs(utils.TemplateFuncs()).
			ParseFiles("templates/create_post.html")
		if err != nil {
			log.Printf("Error parsing template templates/create_post.html: %v", err)
			h.renderError500(w, r, fmt.Errorf("failed to parse create_post template: %v", err))
			return
		}

		if err := tmpl.ExecuteTemplate(w, "create_post", data); err != nil {
			log.Printf("Error executing template templates/create_post.html: %v", err)
			h.renderError500(w, r, fmt.Errorf("failed to execute create_post template: %v", err))
			return
		}

	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			log.Printf("Failed to parse form: %v", err)
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		title := strings.TrimSpace(r.FormValue("title"))
		content := strings.TrimSpace(r.FormValue("content"))
		selectedCategories := r.Form["categories"] // массив выбранных категорий

		log.Printf("Form data - Title: '%s', Content length: %d, Categories: %v", title, len(content), selectedCategories)

		// Validate post data using utils function
		isValid, validationError := utils.ValidatePostData(title, content)
		if !isValid {

			// Determine which field has the error
			var titleError, contentError string
			if strings.Contains(validationError, "Title") {
				titleError = validationError
			} else if strings.Contains(validationError, "Content") {
				contentError = validationError
			}

			// Show form with validation errors
			categories, err := database.GetAllCategories(h.db)
			if err != nil {
				h.renderError500(w, r, fmt.Errorf("failed to load categories: %v", err))
				return
			}

			data := struct {
				User         *models.User
				Categories   []models.Category
				IsLoggedIn   bool
				Flash        string
				FlashClass   string
				Title        string
				Content      string
				TitleError   string
				ContentError string
			}{
				User:         user,
				Categories:   categories,
				IsLoggedIn:   true,
				Title:        title,
				Content:      content,
				TitleError:   titleError,
				ContentError: contentError,
			}

			tmpl, err := template.New("create_post").
				Funcs(utils.TemplateFuncs()).
				ParseFiles("templates/create_post.html")
			if err != nil {
				h.renderError500(w, r, fmt.Errorf("failed to parse create_post template: %v", err))
				return
			}

			if err := tmpl.ExecuteTemplate(w, "create_post", data); err != nil {
				h.renderError500(w, r, fmt.Errorf("failed to execute create_post template: %v", err))
			}
			return
		}

		// Проверяем, что выбрана хотя бы одна категория
		if len(selectedCategories) == 0 {
			// Отображаем форму с ошибкой
			categories, err := database.GetAllCategories(h.db)
			if err != nil {
				h.renderError500(w, r, fmt.Errorf("failed to load categories: %v", err))
				return
			}

			data := struct {
				User         *models.User
				Categories   []models.Category
				IsLoggedIn   bool
				Flash        string
				FlashClass   string
				Title        string
				Content      string
				TitleError   string
				ContentError string
			}{
				User:       user,
				Categories: categories,
				IsLoggedIn: true,
				Flash:      "Please select at least one category for your post.",
				FlashClass: "error",
				Title:      title,
				Content:    content,
			}

			tmpl, err := template.New("create_post").
				Funcs(utils.TemplateFuncs()).
				ParseFiles("templates/create_post.html")
			if err != nil {
				h.renderError500(w, r, fmt.Errorf("failed to parse create_post template: %v", err))
				return
			}

			if err := tmpl.ExecuteTemplate(w, "create_post", data); err != nil {
				h.renderError500(w, r, fmt.Errorf("failed to execute create_post template: %v", err))
				return
			}
			return
		}

		// Validate that all submitted category IDs exist in the database
		var categoryIDs []int
		for _, catStr := range selectedCategories {
			catID, err := strconv.Atoi(catStr)
			if err != nil || catID <= 0 {
				h.renderError400(w, r, "Invalid category selection.")
				return
			}
			categoryIDs = append(categoryIDs, catID)
		}

		placeholders := strings.Repeat("?,", len(categoryIDs)-1) + "?"
		catArgs := make([]interface{}, len(categoryIDs))
		for i, id := range categoryIDs {
			catArgs[i] = id
		}
		var validCount int
		catCheckQuery := fmt.Sprintf("SELECT COUNT(*) FROM categories WHERE id IN (%s)", placeholders)
		if err := h.db.QueryRow(catCheckQuery, catArgs...).Scan(&validCount); err != nil || validCount != len(categoryIDs) {
			log.Printf("Invalid category IDs submitted: %v (valid: %d)", categoryIDs, validCount)
			categories, err2 := database.GetAllCategories(h.db)
			if err2 != nil {
				h.renderError500(w, r, fmt.Errorf("failed to load categories: %v", err2))
				return
			}
			data := struct {
				User         *models.User
				Categories   []models.Category
				IsLoggedIn   bool
				Flash        string
				FlashClass   string
				Title        string
				Content      string
				TitleError   string
				ContentError string
			}{
				User:       user,
				Categories: categories,
				IsLoggedIn: true,
				Flash:      "Invalid category selection. Please select categories from the list.",
				FlashClass: "error",
				Title:      title,
				Content:    content,
			}
			tmpl, err2 := template.New("create_post").Funcs(utils.TemplateFuncs()).ParseFiles("templates/create_post.html")
			if err2 != nil {
				h.renderError500(w, r, fmt.Errorf("failed to parse create_post template: %v", err2))
				return
			}
			if err2 := tmpl.ExecuteTemplate(w, "create_post", data); err2 != nil {
				h.renderError500(w, r, fmt.Errorf("failed to execute create_post template: %v", err2))
			}
			return
		}

		// Создаем пост
		postID, err := CreatePost(h.db, user.ID, title, content)
		if err != nil {
			log.Printf("Failed to create post: %v", err)
			h.renderError500(w, r, fmt.Errorf("failed to create post: %v", err))
			return
		}

		// Сохраняем категории для поста
		for _, cat := range selectedCategories {
			catID, _ := strconv.Atoi(cat)
			_, err := h.db.Exec("INSERT OR IGNORE INTO post_categories (post_id, category_id) VALUES (?, ?)", postID, catID)
			if err != nil {
				log.Printf("Failed to insert post_category: %v", err)
			}
		}

		// Редирект на страницу поста
		http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// LikePostHandler handles post likes
// LikePostHandler ставит лайк посту
func (h *Handler) LikePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	postIDStr := r.FormValue("post_id")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		h.renderError400(w, r, "Invalid post ID format")
		return
	}

	// Check current user's reaction to this post
	var currentReaction sql.NullBool
	err = h.db.QueryRow("SELECT is_like FROM post_likes WHERE post_id = ? AND user_id = ?", postID, userID).Scan(&currentReaction)

	if err == sql.ErrNoRows {
		// No existing reaction, insert new like
		_, err = h.db.Exec("INSERT INTO post_likes (post_id, user_id, is_like) VALUES (?, ?, 1)", postID, userID)
	} else if err != nil {
		log.Printf("Failed to check existing reaction for post %d: %v", postID, err)
		h.renderError500(w, r, fmt.Errorf("failed to like post: %v", err))
		return
	} else {
		// Existing reaction found
		if currentReaction.Valid && currentReaction.Bool {
			// User already liked, remove the like
			_, err = h.db.Exec("DELETE FROM post_likes WHERE post_id = ? AND user_id = ?", postID, userID)
		} else {
			// User had dislike or no reaction, set to like
			_, err = h.db.Exec("UPDATE post_likes SET is_like = 1 WHERE post_id = ? AND user_id = ?", postID, userID)
		}
	}

	if err != nil {
		// Check if it's a FOREIGN KEY constraint error (post doesn't exist)
		if utils.IsForeignKeyConstraintError(err) {
			h.renderError404(w, r)
			return
		}
		log.Printf("Failed to update like for post %d: %v", postID, err)
		h.renderError500(w, r, fmt.Errorf("failed to like post: %v", err))
		return
	}

	// Check if this is an AJAX request
	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" && r.Header.Get("X-Requested-With") == "XMLHttpRequest" ||
		strings.Contains(r.Header.Get("Accept"), "application/json") {
		// Return JSON response for AJAX
		likes, dislikes := h.getPostLikesDislikes(postID)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"likes": %d, "dislikes": %d}`, likes, dislikes)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}

// DislikePostHandler ставит дизлайк посту
func (h *Handler) DislikePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	postIDStr := r.FormValue("post_id")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		h.renderError400(w, r, "Invalid post ID format")
		return
	}

	// Check current user's reaction to this post
	var currentReaction sql.NullBool
	err = h.db.QueryRow("SELECT is_like FROM post_likes WHERE post_id = ? AND user_id = ?", postID, userID).Scan(&currentReaction)

	if err == sql.ErrNoRows {
		// No existing reaction, insert new dislike
		_, err = h.db.Exec("INSERT INTO post_likes (post_id, user_id, is_like) VALUES (?, ?, 0)", postID, userID)
	} else if err != nil {
		log.Printf("Failed to check existing reaction for post %d: %v", postID, err)
		h.renderError500(w, r, fmt.Errorf("failed to dislike post: %v", err))
		return
	} else {
		// Existing reaction found
		if currentReaction.Valid && !currentReaction.Bool {
			// User already disliked, remove the dislike
			_, err = h.db.Exec("DELETE FROM post_likes WHERE post_id = ? AND user_id = ?", postID, userID)
		} else {
			// User had like or no reaction, set to dislike
			_, err = h.db.Exec("UPDATE post_likes SET is_like = 0 WHERE post_id = ? AND user_id = ?", postID, userID)
		}
	}

	if err != nil {
		// Check if it's a FOREIGN KEY constraint error (post doesn't exist)
		if utils.IsForeignKeyConstraintError(err) {
			h.renderError404(w, r)
			return
		}
		log.Printf("Failed to update dislike for post %d: %v", postID, err)
		h.renderError500(w, r, fmt.Errorf("failed to dislike post: %v", err))
		return
	}

	// Check if this is an AJAX request
	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" && r.Header.Get("X-Requested-With") == "XMLHttpRequest" ||
		strings.Contains(r.Header.Get("Accept"), "application/json") {
		// Return JSON response for AJAX
		likes, dislikes := h.getPostLikesDislikes(postID)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"likes": %d, "dislikes": %d}`, likes, dislikes)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}

// CreateCommentHandler handles comment creation
func (h *Handler) CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Получаем userID из сессии
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, err := database.GetUserByID(h.db, userID)
	if err != nil {
		log.Printf("Failed to load user %d: %v", userID, err)
		h.renderError500(w, r, fmt.Errorf("failed to load user %d: %v", userID, err))
		return
	}

	// Парсим форму
	if err := r.ParseForm(); err != nil {
		log.Printf("Failed to parse form: %v", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	postIDStr := r.FormValue("post_id")
	content := strings.TrimSpace(r.FormValue("content"))

	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		log.Printf("Invalid post_id: %s err=%v", postIDStr, err)
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	// Validate comment data using utils function
	isValid, validationError := utils.ValidateCommentData(content)
	if !isValid {
		// Instead of 400, redirect back to post with error message
		http.Redirect(w, r, fmt.Sprintf("/post/%d?error=%s", postID, url.QueryEscape(validationError)), http.StatusSeeOther)
	}

	// Вставляем в БД
	q := `INSERT INTO comments (post_id, user_id, content, created_at) VALUES (?, ?, ?, datetime('now'))`
	_, err = h.db.Exec(q, postID, user.ID, content)
	if err != nil {
		log.Printf("Failed to insert comment (post=%d user=%d): %v", postID, user.ID, err)
		h.renderError500(w, r, fmt.Errorf("failed to create comment: %v", err))
		return
	}

	// Редирект обратно на страницу поста
	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}

// LikeCommentHandler handles comment likes
func (h *Handler) LikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	commentIDStr := r.FormValue("comment_id")
	commentID, err := strconv.Atoi(commentIDStr)
	if err != nil {
		h.renderError400(w, r, "Invalid comment ID format")
		return
	}

	// Check current user's reaction to this comment
	var currentReaction sql.NullBool
	err = h.db.QueryRow("SELECT is_like FROM comment_likes WHERE comment_id = ? AND user_id = ?", commentID, userID).Scan(&currentReaction)

	if err == sql.ErrNoRows {
		// No existing reaction, insert new like
		_, err = h.db.Exec("INSERT INTO comment_likes (comment_id, user_id, is_like) VALUES (?, ?, 1)", commentID, userID)
	} else if err != nil {
		log.Printf("Failed to check existing reaction for comment %d: %v", commentID, err)
		h.renderError500(w, r, fmt.Errorf("failed to like comment: %v", err))
		return
	} else {
		// Existing reaction found
		if currentReaction.Valid && currentReaction.Bool {
			// User already liked, remove the like
			_, err = h.db.Exec("DELETE FROM comment_likes WHERE comment_id = ? AND user_id = ?", commentID, userID)
		} else {
			// User had dislike or no reaction, set to like
			_, err = h.db.Exec("UPDATE comment_likes SET is_like = 1 WHERE comment_id = ? AND user_id = ?", commentID, userID)
		}
	}

	if err != nil {
		// Check if it's a FOREIGN KEY constraint error (comment doesn't exist)
		if utils.IsForeignKeyConstraintError(err) {
			h.renderError404(w, r)
			return
		}
		log.Printf("Failed to update like for comment %d: %v", commentID, err)
		h.renderError500(w, r, fmt.Errorf("failed to like comment: %v", err))
		return
	}

	// Check if this is an AJAX request
	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" && r.Header.Get("X-Requested-With") == "XMLHttpRequest" ||
		strings.Contains(r.Header.Get("Accept"), "application/json") {
		// Return JSON response for AJAX
		likes, dislikes := h.getCommentLikesDislikes(commentID)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"likes": %d, "dislikes": %d}`, likes, dislikes)
		return
	}

	// Get the post ID to redirect back to the post
	var postID int
	err = h.db.QueryRow("SELECT post_id FROM comments WHERE id = ?", commentID).Scan(&postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			h.renderError404(w, r)
			return
		}
		h.renderError500(w, r, err)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}

// DislikeCommentHandler handles comment dislikes
func (h *Handler) DislikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	commentIDStr := r.FormValue("comment_id")
	commentID, err := strconv.Atoi(commentIDStr)
	if err != nil {
		h.renderError400(w, r, "Invalid comment ID format")
		return
	}

	// Check current user's reaction to this comment
	var currentReaction sql.NullBool
	err = h.db.QueryRow("SELECT is_like FROM comment_likes WHERE comment_id = ? AND user_id = ?", commentID, userID).Scan(&currentReaction)

	if err == sql.ErrNoRows {
		// No existing reaction, insert new dislike
		_, err = h.db.Exec("INSERT INTO comment_likes (comment_id, user_id, is_like) VALUES (?, ?, 0)", commentID, userID)
	} else if err != nil {
		log.Printf("Failed to check existing reaction for comment %d: %v", commentID, err)
		h.renderError500(w, r, fmt.Errorf("failed to dislike comment: %v", err))
		return
	} else {
		// Existing reaction found
		if currentReaction.Valid && !currentReaction.Bool {
			// User already disliked, remove the dislike
			_, err = h.db.Exec("DELETE FROM comment_likes WHERE comment_id = ? AND user_id = ?", commentID, userID)
		} else {
			// User had like or no reaction, set to dislike
			_, err = h.db.Exec("UPDATE comment_likes SET is_like = 0 WHERE comment_id = ? AND user_id = ?", commentID, userID)
		}
	}

	if err != nil {
		// Check if it's a FOREIGN KEY constraint error (comment doesn't exist)
		if utils.IsForeignKeyConstraintError(err) {
			h.renderError404(w, r)
			return
		}
		log.Printf("Failed to update dislike for comment %d: %v", commentID, err)
		h.renderError500(w, r, fmt.Errorf("failed to dislike comment: %v", err))
		return
	}

	// Check if this is an AJAX request
	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" && r.Header.Get("X-Requested-With") == "XMLHttpRequest" ||
		strings.Contains(r.Header.Get("Accept"), "application/json") {
		// Return JSON response for AJAX
		likes, dislikes := h.getCommentLikesDislikes(commentID)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"likes": %d, "dislikes": %d}`, likes, dislikes)
		return
	}

	// Get the post ID to redirect back to the post
	var postID int
	err = h.db.QueryRow("SELECT post_id FROM comments WHERE id = ?", commentID).Scan(&postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			h.renderError404(w, r)
			return
		}
		h.renderError500(w, r, err)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}

// FilterByCategoryHandler handles category filtering with multiple categories support
func (h *Handler) FilterByCategoryHandler(w http.ResponseWriter, r *http.Request) {
	// Get all categories parameter values (multiple possible)
	categoryIDStrings := r.URL.Query()["categories"]

	// If no categories specified, redirect to home
	if len(categoryIDStrings) == 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Convert string IDs to integers
	var categoryIDs []int
	for _, idStr := range categoryIDStrings {
		categoryID, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Invalid category ID", http.StatusBadRequest)
			return
		}
		categoryIDs = append(categoryIDs, categoryID)
	}

	// Get posts by multiple categories
	posts, err := database.GetPostsByCategories(h.db, categoryIDs)
	if err != nil {
		h.renderError500(w, r, fmt.Errorf("failed to fetch posts: %v", err))
		return
	}

	// Get all categories (for sidebar)
	categories, err := database.GetAllCategories(h.db)
	if err != nil {
		h.renderError500(w, r, fmt.Errorf("failed to fetch categories: %v", err))
		return
	}

	// Get user if logged in
	var user *models.User
	var isLoggedIn bool
	if userID, err := middleware.GetUserIDFromSession(r, h.db); err == nil {
		user, _ = database.GetUserByID(h.db, userID)
		isLoggedIn = true
	}

	// Prepare data for template
	data := struct {
		User               *models.User
		Posts              []models.Post
		Categories         []models.Category
		SelectedCategories []int
		IsLoggedIn         bool
		Title              string
	}{
		User:               user,
		Posts:              posts,
		Categories:         categories,
		SelectedCategories: categoryIDs,
		IsLoggedIn:         isLoggedIn,
		Title:              "Forum Home - Filtered Posts",
	}
	tmpl, err := template.New("home.html").Funcs(utils.TemplateFuncs()).ParseFiles("templates/home.html")
	if err != nil {
		h.renderError500(w, r, fmt.Errorf("failed to parse home template: %v", err))
		return
	}

	if err := tmpl.Execute(w, data); err != nil {
		h.renderError500(w, r, fmt.Errorf("failed to render template: %v", err))
	}
}

// MyPostsHandler handles showing user's own posts
func (h *Handler) MyPostsHandler(w http.ResponseWriter, r *http.Request) {
	// достаём userID из контекста
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// получаем пользователя
	user, err := database.GetUserByID(h.db, userID)
	if err != nil {
		h.renderError500(w, r, fmt.Errorf("failed to load user %d: %v", userID, err))
		return
	}

	// Parse category filters from URL
	categoryIDsStr := r.URL.Query()["categories"]
	var categoryIDs []int
	for _, idStr := range categoryIDsStr {
		if id, err := strconv.Atoi(idStr); err == nil {
			categoryIDs = append(categoryIDs, id)
		}
	}

	// получаем посты пользователя с фильтрацией по категориям
	var posts []models.Post
	if len(categoryIDs) > 0 {
		posts, err = database.GetPostsByUserIDAndCategories(h.db, userID, categoryIDs)
	} else {
		posts, err = database.GetPostsByUserID(h.db, userID)
	}
	if err != nil {
		h.renderError500(w, r, fmt.Errorf("failed to fetch user posts: %v", err))
		return
	}

	// добавляем категории для навигации
	categories, err := database.GetAllCategories(h.db)
	if err != nil {
		log.Printf("Failed to get categories: %v", err)
		categories = []models.Category{}
	}

	// обновляем структуру данных
	fullData := struct {
		User               *models.User
		Posts              []models.Post
		Categories         []models.Category
		IsLoggedIn         bool
		Title              string
		SelectedCategories []int
	}{
		User:               user,
		Posts:              posts,
		Categories:         categories,
		IsLoggedIn:         true,
		Title:              "My Posts",
		SelectedCategories: categoryIDs,
	}

	// рендерим с шаблоном my_posts.html
	tmpl, err := template.New("my_posts").Funcs(utils.TemplateFuncs()).ParseFiles("templates/my_posts.html")
	if err != nil {
		h.renderError500(w, r, fmt.Errorf("failed to parse my_posts template: %v", err))
		return
	}

	if err := tmpl.ExecuteTemplate(w, "my_posts", fullData); err != nil {
		h.renderError500(w, r, fmt.Errorf("failed to render template: %v", err))
	}
}

// LikedPostsHandler handles showing user's liked posts
func (h *Handler) LikedPostsHandler(w http.ResponseWriter, r *http.Request) {
	// достаём userID из контекста
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// получаем пользователя
	user, err := database.GetUserByID(h.db, userID)
	if err != nil {
		h.renderError500(w, r, fmt.Errorf("failed to load user %d: %v", userID, err))
		return
	}

	// Parse category filters from URL
	categoryIDsStr := r.URL.Query()["categories"]
	var categoryIDs []int
	for _, idStr := range categoryIDsStr {
		if id, err := strconv.Atoi(idStr); err == nil {
			categoryIDs = append(categoryIDs, id)
		}
	}

	// получаем лайкнутые посты с фильтрацией по категориям
	var posts []models.Post
	if len(categoryIDs) > 0 {
		posts, err = database.GetLikedPostsByCategories(h.db, userID, categoryIDs)
	} else {
		posts, err = database.GetLikedPosts(h.db, userID)
	}
	if err != nil {
		h.renderError500(w, r, fmt.Errorf("failed to fetch liked posts: %v", err))
		return
	}

	// добавляем категории для навигации
	categories, err := database.GetAllCategories(h.db)
	if err != nil {
		log.Printf("Failed to get categories: %v", err)
		categories = []models.Category{}
	}

	// обновляем структуру данных
	fullData := struct {
		User               *models.User
		Posts              []models.Post
		Categories         []models.Category
		IsLoggedIn         bool
		Title              string
		SelectedCategories []int
	}{
		User:               user,
		Posts:              posts,
		Categories:         categories,
		IsLoggedIn:         true,
		Title:              "Liked Posts",
		SelectedCategories: categoryIDs,
	}

	// рендерим с шаблоном liked_posts.html
	tmpl, err := template.New("liked_posts").Funcs(utils.TemplateFuncs()).ParseFiles("templates/liked_posts.html")
	if err != nil {
		h.renderError500(w, r, fmt.Errorf("failed to parse liked_posts template: %v", err))
		return
	}

	if err := tmpl.ExecuteTemplate(w, "liked_posts", fullData); err != nil {
		h.renderError500(w, r, fmt.Errorf("failed to render template: %v", err))
	}
}

// Функция проверки email с регулярным выражением
func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func hasCyrillic(s string) bool {
	cyrillicRegex := regexp.MustCompile(`\p{Cyrillic}`)
	return cyrillicRegex.MatchString(s)
}

func isAllowedEmailDomain(email string) bool {
	allowedDomains := []string{
		"gmail.com", "googlemail.com",
		"mail.ru", "inbox.ru", "bk.ru", "list.ru",
		"yahoo.com", "yahoo.co.uk", "yahoo.fr", "yahoo.de",
		"hotmail.com", "hotmail.co.uk", "hotmail.fr",
		"outlook.com", "outlook.fr", "outlook.de",
		"live.com", "live.co.uk", "live.fr",
		"icloud.com", "me.com", "mac.com",
		"protonmail.com", "proton.me",
		"yandex.ru", "yandex.com", "yandex.kz",
		"rambler.ru",
	}
	parts := strings.SplitN(email, "@", 2)
	if len(parts) != 2 {
		return false
	}
	domain := strings.ToLower(parts[1])
	for _, allowed := range allowedDomains {
		if domain == allowed {
			return true
		}
	}
	return false
}

// Функция проверки username (буквы, цифры, пробелы, подчеркивания и дефисы)
func isValidUsername(username string) bool {
	usernameRegex := regexp.MustCompile(`^[a-zA-Z0-9 _-]+$`)
	return usernameRegex.MatchString(username)
}

func (h *Handler) PanicMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				h.renderError500(w, r, fmt.Errorf("panic: %v", rec))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// MethodRestrictionMiddleware ensures only GET and POST requests are allowed.
// For any other HTTP method it returns 403 Forbidden.
func (h *Handler) MethodRestrictionMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			// Explicitly return 403 Forbidden for methods other than GET and POST
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
