package handlers

import (
	"database/sql"
	"fmt"
	"html/template"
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
	path := strings.TrimPrefix(r.URL.Path, "/profile/")
	username := strings.TrimSuffix(path, "/")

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
		http.Error(w, "Error loading profile", http.StatusInternalServerError)
		return
	}

	// Get user posts
	posts, err := database.GetPostsByUserID(h.db, profileUser.ID)
	if err != nil {
		http.Error(w, "Error loading posts", http.StatusInternalServerError)
		return
	}

	// Get user comments
	comments, err := database.GetCommentsByUserID(h.db, profileUser.ID)
	if err != nil {
		http.Error(w, "Error loading comments", http.StatusInternalServerError)
		return
	}

	// Get user statistics
	stats, err := h.getUserStats(profileUser.ID)
	if err != nil {
		http.Error(w, "Error loading statistics", http.StatusInternalServerError)
		return
	}

	data := ProfileData{
		User:         user,
		ProfileUser:  profileUser,
		Posts:        posts,
		Comments:     comments,
		UserStats:    stats,
		IsOwnProfile: user != nil && user.ID == profileUser.ID,
	}

	tmpl := template.Must(template.New("profile").Funcs(utils.TemplateFuncs()).ParseFiles("web/templates/profile/view.html"))
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
	}
}

// ProfileEditHandler handles profile editing form display
func (h *Handler) ProfileEditHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, err := database.GetUserByID(h.db, userID)
	if err != nil {
		http.Error(w, "Error loading user", http.StatusInternalServerError)
		return
	}

	data := ProfileData{
		User:        user,
		ProfileUser: user,
		CSRFToken:   h.generateCSRFToken(),
	}

	tmpl := template.Must(template.New("profile-edit").Funcs(utils.TemplateFuncs()).ParseFiles("web/templates/profile/edit.html"))
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
	}
}

// ProfileUpdateHandler handles profile update form submission
func (h *Handler) ProfileUpdateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := middleware.GetUserIDFromSession(r, h.db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, err := database.GetUserByID(h.db, userID)
	if err != nil {
		http.Error(w, "Error loading user", http.StatusInternalServerError)
		return
	}

	// Parse form data
	err = r.ParseForm()
	if err != nil {
		h.renderProfileEditWithError(w, user, "Error parsing form data")
		return
	}

	avatar := strings.TrimSpace(r.FormValue("avatar"))
	bio := strings.TrimSpace(r.FormValue("bio"))

	// Validate form data
	if err := h.validateProfileData(avatar, bio); err != nil {
		h.renderProfileEditWithError(w, user, err.Error())
		return
	}

	// Update user profile
	err = database.UpdateUserProfile(h.db, user.ID, avatar, bio)
	if err != nil {
		h.renderProfileEditWithError(w, user, "Error updating profile")
		return
	}

	// Redirect to profile page
	http.Redirect(w, r, fmt.Sprintf("/profile/%s", user.Username), http.StatusSeeOther)
}

// Helper functions

func (h *Handler) getUserStats(userID int) (UserStats, error) {
	var stats UserStats

	// Get post count
	postCount, err := database.GetUserPostCount(h.db, userID)
	if err != nil {
		return stats, err
	}

	// Get comment count
	commentCount, err := database.GetUserCommentCount(h.db, userID)
	if err != nil {
		return stats, err
	}

	// Get like count
	likeCount, err := database.GetUserLikeCount(h.db, userID)
	if err != nil {
		return stats, err
	}

	// Get dislike count
	dislikeCount, err := database.GetUserDislikeCount(h.db, userID)
	if err != nil {
		return stats, err
	}

	// Get user join date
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

func (h *Handler) validateProfileData(avatar, bio string) error {
	// Validate avatar URL if provided
	if avatar != "" {
		if !utils.IsValidURL(avatar) {
			return fmt.Errorf("Invalid avatar URL format")
		}
		if !utils.IsValidImageURL(avatar) {
			return fmt.Errorf("Avatar URL must point to an image file")
		}
	}

	// Validate bio length
	if len(bio) > 500 {
		return fmt.Errorf("Bio must be 500 characters or less")
	}

	return nil
}

func (h *Handler) renderProfileEditWithError(w http.ResponseWriter, user *models.User, errorMsg string) {
	data := ProfileData{
		User:        user,
		ProfileUser: user,
		Error:       errorMsg,
		CSRFToken:   h.generateCSRFToken(),
	}

	tmpl := template.Must(template.New("profile-edit").Funcs(utils.TemplateFuncs()).ParseFiles("web/templates/profile/edit.html"))
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
	}
}

func (h *Handler) generateCSRFToken() string {
	// Simple CSRF token generation - in production, use a proper implementation
	return "csrf_token_placeholder"
}
