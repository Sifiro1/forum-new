package utils

import (
	"html/template"
	"strings"
	"time"
	"unicode/utf8"
)

// TemplateFuncs returns a map of custom template functions
func TemplateFuncs() template.FuncMap {
	return template.FuncMap{
		"formatTime": formatTime,
		"truncate":   truncate,
		"initials":   initials,
		"add":        add,
		"sub":        sub,
		"contains":   contains,
	}
}

// IsForeignKeyConstraintError checks if an error is a FOREIGN KEY constraint error
func IsForeignKeyConstraintError(err error) bool {
	if err == nil {
		return false
	}
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "foreign key constraint failed") ||
		strings.Contains(errStr, "constraint failed")
}

// formatTime formats time in a readable format
func formatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04")
}

// truncate truncates a string to the specified length
func truncate(s string, length int) string {
	if len(s) <= length {
		return s
	}
	return s[:length] + "..."
}

// initials returns the initials of a string
func initials(s string) string {
	if len(s) == 0 {
		return "?"
	}
	if len(s) <= 2 {
		return s
	}
	return s[:2]
}

// add adds two numbers
func add(a, b int) int {
	return a + b
}

// sub subtracts two numbers
func sub(a, b int) int {
	return a - b
}

// contains checks if a slice contains a specific element
func contains(slice []int, item int) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// ValidatePostData validates post data for validity
func ValidatePostData(title, content string) (bool, string) {
	// Trim spaces at the beginning and end
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)

	// Check for empty strings
	if title == "" {
		return false, "Title cannot be empty"
	}

	if content == "" {
		return false, "Content cannot be empty"
	}

	// Check minimum title length
	if utf8.RuneCountInString(title) < 3 {
		return false, "Title must contain at least 3 characters"
	}
	// Check maximum title length
	if utf8.RuneCountInString(title) > 120 {
		return false, "Title cannot exceed 120 characters"
	}

	// Check minimum content length
	if utf8.RuneCountInString(content) < 10 {
		return false, "Content must contain at least 10 characters"
	}

	// Check maximum content length
	if utf8.RuneCountInString(content) > 5000 {
		return false, "Content cannot exceed 5000 characters"
	}

	return true, ""
}

// ValidateCommentData validates comment data for validity
func ValidateCommentData(content string) (bool, string) {
	content = strings.TrimSpace(content)

	if content == "" {
		return false, "Comment content cannot be empty"
	}

	runeCount := utf8.RuneCountInString(content)
	if runeCount < 1 { // Изменили условие на 1 символ
		return false, "Comment content must contain at least 1 character"
	}

	if runeCount > 1000 {
		return false, "Comment content cannot exceed 1000 characters"
	}

	return true, ""
}

// IsValidURL checks if a string is a valid URL
func IsValidURL(str string) bool {
	if str == "" {
		return true // Empty string is considered valid (optional field)
	}

	// Simple URL validation - check for http/https prefix
	return strings.HasPrefix(str, "http://") || strings.HasPrefix(str, "https://")
}

// IsValidImageURL checks if a URL points to an image file
func IsValidImageURL(str string) bool {
	if str == "" {
		return true // Empty string is considered valid (optional field)
	}

	imageExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".svg"}
	str = strings.ToLower(str)

	for _, ext := range imageExtensions {
		if strings.HasSuffix(str, ext) {
			return true
		}
	}

	return false
}

// FormatTimeAgo formats a time as "X ago" string
func FormatTimeAgo(t interface{}) string {
	var timeVal time.Time

	switch v := t.(type) {
	case time.Time:
		timeVal = v
	case *time.Time:
		if v != nil {
			timeVal = *v
		} else {
			return "unknown"
		}
	default:
		return "unknown"
	}

	return formatTime(timeVal)
}
