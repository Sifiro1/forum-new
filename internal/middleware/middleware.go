package middleware

import (
    "database/sql"
    "net/http"
)

func AuthMiddleware(db *sql.DB) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Placeholder: Check session cookie and validate in sessions table
            // Redirect to /login if invalid
            http.Redirect(w, r, "/login", http.StatusSeeOther)
        })
    }
}