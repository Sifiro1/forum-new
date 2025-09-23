package handlers

import (
	"forum/internal/database"
	"forum/internal/middleware"
	"forum/internal/models"
	"forum/internal/utils"
	"html/template"
	"net/http"
	"strings"
)

// ProfileHandler handles user profile display
func (h *Handler) ProfileHandler(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimPrefix(r.URL.Path, "/profile/")
	user, err := database.GetUserByUsername(h.db, username)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	posts, err := database.GetPostsByUserID(h.db, user.ID)
	if err != nil {
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}
	postCount, _ := database.GetUserPostCount(h.db, user.ID)
	commentCount, _ := database.GetUserCommentCount(h.db, user.ID)
	likeCount, _ := database.GetUserLikeCount(h.db, user.ID)
	dislikeCount, _ := database.GetUserDislikeCount(h.db, user.ID)
	var isLoggedIn bool
	var currentUser *models.User
	if userID, err := middleware.GetUserIDFromSession(r, h.db); err == nil {
		currentUser, _ = database.GetUserByID(h.db, userID)
		isLoggedIn = true
	}
	data := struct {
		User         *models.User
		Posts        []models.Post
		PostCount    int
		CommentCount int
		LikeCount    int
		DislikeCount int
		IsLoggedIn   bool
		CurrentUser  *models.User
	}{
		User:         user,
		Posts:        posts,
		PostCount:    postCount,
		CommentCount: commentCount,
		LikeCount:    likeCount,
		DislikeCount: dislikeCount,
		IsLoggedIn:   isLoggedIn,
		CurrentUser:  currentUser,
	}
	tmpl := template.Must(template.New("profile").Funcs(utils.TemplateFuncs()).ParseFiles("templates/profile.html"))
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
	}
}
