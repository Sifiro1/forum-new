package handlers

import (
    "database/sql"
    "github.com/google/uuid"
    "golang.org/x/crypto/bcrypt"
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
    http.Error(w, "Login not implemented", http.StatusNotImplemented)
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
