// RegisterHandler handles user registration (DEBUG VERSION)
func (h *Handler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("=== REGISTER HANDLER DEBUG ===")
	log.Printf("Method: %s", r.Method)
	log.Printf("URL: %s", r.URL.String())
	
	if r.Method == "GET" {
		log.Println("Serving GET request - showing register form")
		tmpl := template.Must(template.New("register").Funcs(utils.TemplateFuncs()).ParseFiles("web/templates/register.html"))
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
