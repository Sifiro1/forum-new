package handlers

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"

	"forum/internal/database"
	"forum/internal/middleware"
	"forum/internal/models"
	"forum/internal/utils"
)

// ProfileData represents data for profile templates
type ProfileData struct {
	User         *models.User
	ProfileUser  *models.User
	Posts        []models.Post
	Comments     []models.Comment
	UserStats    UserStats
	IsOwnProfile bool
	CSRFToken    string
	Error        string
	ActiveTab    string
	IsLoggedIn   bool
}

// UserStats represents user statistics
type UserStats struct {
	PostCount    int
	CommentCount int
	LikeCount    int
	DislikeCount int
	JoinedAt     string
}

// ProfileHandler handles profile viewing
func (h *Handler) ProfileHandler(w http.ResponseWriter, r *http.Request) {
	// Extract username from URL path /profile/{username}
	username := strings.TrimPrefix(r.URL.Path, "/profile/")
	username = strings.TrimSuffix(username, "/")

	if username == "" {
		http.Error(w, "Username is required", http.StatusBadRequest)
		return
	}

	// Get current user if logged in
	var user *models.User
	if userID, err := middleware.GetUserIDFromSession(r, h.db); err == nil {
		user, _ = database.GetUserByID(h.db, userID)
	}

	profileUser, err := database.GetUserByUsername(h.db, username)
	if err == sql.ErrNoRows {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	} else if err != nil {
		log.Printf("Error loading profile user from DB: %v", err)
		h.renderError500(w, r, fmt.Errorf("failed to load profile user %s: %v", username, err))
		return
	}

	// Get user posts
	posts, err := database.GetPostsByUserID(h.db, profileUser.ID)
	if err != nil {
		log.Printf("Error loading posts for user %d: %v", profileUser.ID, err)
		h.renderError500(w, r, fmt.Errorf("failed to load posts for user %d: %v", profileUser.ID, err))
		return
	}

	// Get user comments
	comments, err := database.GetCommentsByUserID(h.db, profileUser.ID)
	if err != nil {
		log.Printf("Error loading comments for user %d: %v", profileUser.ID, err)
		h.renderError500(w, r, fmt.Errorf("failed to load comments for user %d: %v", profileUser.ID, err))
		return
	}

	// Get user statistics
	stats, err := h.getUserStats(profileUser.ID)
	if err != nil {
		log.Printf("Error loading stats for user %d: %v", profileUser.ID, err)
		h.renderError500(w, r, fmt.Errorf("failed to load statistics for user %d: %v", profileUser.ID, err))
		return
	}

	tab := r.URL.Query().Get("tab")
	if tab == "" {
		tab = "posts" // по умолчанию показываем посты
	}

	data := ProfileData{
		User:         user,
		ProfileUser:  profileUser,
		Posts:        posts,
		Comments:     comments,
		UserStats:    stats,
		IsOwnProfile: user != nil && user.ID == profileUser.ID,
		ActiveTab:    tab,
		IsLoggedIn:   user != nil,
	}

	// Parse template and handle parse errors explicitly (чтобы увидеть причину)
	tmpl, err := template.New("profile").Funcs(utils.TemplateFuncs()).ParseFiles("templates/view.html")
	if err != nil {
		log.Printf("Error parsing template templates/view.html: %v", err)
		return
	}

	// Execute and log execution error if any (пока для отладки возвращаем текст ошибки)
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Error executing template templates/view.html: %v", err)
		return
	}
}

// getUserStats вычисляет статистику пользователя
func (h *Handler) getUserStats(userID int) (UserStats, error) {
	var stats UserStats

	// Количество постов
	postCount, err := database.GetUserPostCount(h.db, userID)
	if err != nil {
		return stats, err
	}

	// Количество комментариев
	commentCount, err := database.GetUserCommentCount(h.db, userID)
	if err != nil {
		return stats, err
	}

	// Количество лайков
	likeCount, err := database.GetUserLikeCount(h.db, userID)
	if err != nil {
		return stats, err
	}

	// Количество дизлайков
	dislikeCount, err := database.GetUserDislikeCount(h.db, userID)
	if err != nil {
		return stats, err
	}

	// Дата регистрации пользователя
	user, err := database.GetUserByID(h.db, userID)
	if err != nil {
		return stats, err
	}

	stats = UserStats{
		PostCount:    postCount,
		CommentCount: commentCount,
		LikeCount:    likeCount,
		DislikeCount: dislikeCount,
		JoinedAt:     user.CreatedAt.Format("January 2006"),
	}

	return stats, nil
}
