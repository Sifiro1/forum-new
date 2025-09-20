package handlers

import (
    "database/sql"
    "github.com/google/uuid"
    "net/http"
)

type Dependencies struct {
    DB             *sql.DB
    BcryptCompare  func(hashedPassword, password []byte) error
    BcryptGenerate func(password []byte, cost int) ([]byte, error)
    UUIDNew        func() uuid.UUID
}

type Handlers struct {
    deps *Dependencies
}

func NewHandlers(deps *Dependencies) *Handlers {
    return &Handlers{deps: deps}
}

func (h *Handlers) Home(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Home page not implemented", http.StatusNotImplemented)
}

func (h *Handlers) RegisterForm(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Register form not implemented", http.StatusNotImplemented)
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Register not implemented", http.StatusNotImplemented)
}

func (h *Handlers) LoginForm(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Login form not implemented", http.StatusNotImplemented)
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        http.Error(w, "Bad request", http.StatusBadRequest)
        return
    }
    username := r.FormValue("username")
    password := r.FormValue("password")

    var storedPassword string
    err := h.deps.DB.QueryRow("SELECT password FROM users WHERE username = ?", username).Scan(&storedPassword)
    if err != nil {
        http.Error(w, "Invalid username or password", http.StatusUnauthorized)
        return
    }

    if err := h.deps.BcryptCompare([]byte(storedPassword), []byte(password)); err != nil {
        http.Error(w, "Invalid username or password", http.StatusUnauthorized)
        return
    }

    sessionID := h.deps.UUIDNew().String()
    _, err = h.deps.DB.Exec("INSERT INTO sessions (id, user_id, expires_at) VALUES (?, (SELECT id FROM users WHERE username = ?), datetime('now', '+1 hour'))", sessionID, username)
    if err != nil {
        http.Error(w, "Failed to create session", http.StatusInternalServerError)
        return
    }

    http.SetCookie(w, &http.Cookie{
        Name:  "session_id",
        Value: sessionID,
        Path:  "/",
        MaxAge: 3600,
    })
    http.Redirect(w, r, "/", http.StatusSeeOther)

}

func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Logout not implemented", http.StatusNotImplemented)
}

func (h *Handlers) FilterByCategory(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Filter by category not implemented", http.StatusNotImplemented)
}

func (h *Handlers) CreatePostForm(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Create post form not implemented", http.StatusNotImplemented)
}

func (h *Handlers) CreatePost(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Create post not implemented", http.StatusNotImplemented)
}

func (h *Handlers) LikePost(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Like post not implemented", http.StatusNotImplemented)
}

func (h *Handlers) DislikePost(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Dislike post not implemented", http.StatusNotImplemented)
}

func (h *Handlers) CreateComment(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Create comment not implemented", http.StatusNotImplemented)
}

func (h *Handlers) LikeComment(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Like comment not implemented", http.StatusNotImplemented)
}

func (h *Handlers) DislikeComment(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Dislike comment not implemented", http.StatusNotImplemented)
}

func (h *Handlers) MyPosts(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "My posts not implemented", http.StatusNotImplemented)
}

func (h *Handlers) LikedPosts(w http.ResponseWriter, r *http.Request) {
    http.Error(w, "Liked posts not implemented", http.StatusNotImplemented)
}
