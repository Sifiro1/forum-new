package database

import (
	"database/sql"
	"fmt"
	"forum/internal/models"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// InitDB initializes the SQLite database connection
func InitDB() (*sql.DB, error) {
	// Create data directory if it doesn't exist
	dataDir := "data"
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %v", err)
	}

	// Open database connection
	dbPath := filepath.Join(dataDir, "forum.db")
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	return db, nil
}

// RunMigrations executes all database migrations
func RunMigrations(db *sql.DB) error {
	migrations := []string{
		createUsersTable,
		createCategoriesTable,
		createPostsTable,
		createCommentsTable,
		createPostCategoriesTable,
		createPostLikesTable,
		createCommentLikesTable,
		createSessionsTable,
		insertDefaultCategories,
	}

	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return fmt.Errorf("migration failed: %v", err)
		}
	}

	return nil
}

const createUsersTable = `
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`

const createCategoriesTable = `
CREATE TABLE IF NOT EXISTS categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`

const createPostsTable = `
CREATE TABLE IF NOT EXISTS posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (id)
);
`

const createCommentsTable = `
CREATE TABLE IF NOT EXISTS comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    post_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    content TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (post_id) REFERENCES posts (id),
    FOREIGN KEY (user_id) REFERENCES users (id)
);
`

const createPostCategoriesTable = `
CREATE TABLE IF NOT EXISTS post_categories (
    post_id INTEGER NOT NULL,
    category_id INTEGER NOT NULL,
    PRIMARY KEY (post_id, category_id),
    FOREIGN KEY (post_id) REFERENCES posts (id),
    FOREIGN KEY (category_id) REFERENCES categories (id)
);
`

const createPostLikesTable = `
CREATE TABLE IF NOT EXISTS post_likes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    post_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    is_like BOOLEAN NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(post_id, user_id),
    FOREIGN KEY (post_id) REFERENCES posts (id),
    FOREIGN KEY (user_id) REFERENCES users (id)
);
`

const createCommentLikesTable = `
CREATE TABLE IF NOT EXISTS comment_likes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    comment_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    is_like BOOLEAN NOT NULL,
 me   created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(comment_id, user_id),
    FOREIGN KEY (comment_id) REFERENCES comments (id),
    FOREIGN KEY (user_id) REFERENCES users (id)
);
`

const createSessionsTable = `
CREATE TABLE IF NOT EXISTS sessions (
    id TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL,
    expires_at DATETIME NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (id)
);
`

const insertDefaultCategories = `
INSERT OR IGNORE INTO categories (name, description) VALUES
    ('Job Search', 'Discussions about searching for jobs and career advice'),
    ('Job Offers', 'Posts with job offers and recruitment'),
    ('Company Reviews', 'Reviews and feedback about companies'),
    ('Job Search Tips', 'Tips and advice for job seekers'),
    ('Hiring Tips', 'Advice for employers on hiring and recruitment'),
    ('Internships', 'Internship opportunities and experiences');
`

// Database functions for user profile management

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
} // GetPostsByUserID retrieves all posts by a user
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

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt, &post.Username)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

// GetCommentsByUserID retrieves all comments by a user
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
		err := rows.Scan(&comment.ID, &comment.PostID, &comment.UserID, &comment.Content, &comment.CreatedAt, &comment.Username)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}

	return comments, nil
}

// GetUserPostCount gets the total number of posts by a user
func GetUserPostCount(db *sql.DB, userID int) (int, error) {
	var count int
	query := "SELECT COUNT(*) FROM posts WHERE user_id = ?"
	err := db.QueryRow(query, userID).Scan(&count)
	return count, err
}

// GetUserCommentCount gets the total number of comments by a user
func GetUserCommentCount(db *sql.DB, userID int) (int, error) {
	var count int
	query := "SELECT COUNT(*) FROM comments WHERE user_id = ?"
	err := db.QueryRow(query, userID).Scan(&count)
	return count, err
}

// GetUserLikeCount gets the total number of likes given by a user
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

// GetUserDislikeCount gets the total number of dislikes given by a user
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

// CreatePost creates a new post in the database
func CreatePost(db *sql.DB, userID int, title, content string) (int, error) {
	log.Printf("=== DATABASE CREATE POST DEBUG ===")
	log.Printf("UserID: %d, Title: '%s', Content length: %d", userID, title, len(content))

	query := `INSERT INTO posts (user_id, title, content, created_at) VALUES (?, ?, ?, datetime('now'))`
	log.Printf("SQL Query: %s", query)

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

// GetPostByID retrieves a post by its ID
func GetPostByID(db *sql.DB, postID int) (*models.Post, error) {
	query := `
		SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = ?
	`

	var post models.Post
	err := db.QueryRow(query, postID).Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content, &post.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &post, nil
}
