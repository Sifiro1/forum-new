package database

import (
	"database/sql"
	"forum/internal/models"
)

// GetAllCategories returns all categories ordered by ID
func GetAllCategories(db *sql.DB) ([]models.Category, error) {
	rows, err := db.Query("SELECT id, name FROM categories ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}

	return categories, nil
}

// GetPostCategories returns the category names for a specific post
func GetPostCategories(db *sql.DB, postID int) ([]string, error) {
	query := `
		SELECT c.name
		FROM categories c
		JOIN post_categories pc ON c.id = pc.category_id
		WHERE pc.post_id = ?
	`

	rows, err := db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		categories = append(categories, name)
	}

	return categories, nil
}

// GetCategoriesForPost is an alias for GetPostCategories
func GetCategoriesForPost(db *sql.DB, postID int) ([]string, error) {
	return GetPostCategories(db, postID)
}
