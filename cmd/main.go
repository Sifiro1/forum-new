package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"forum/internal/database"
	"forum/internal/handlers"
	"forum/internal/middleware"
)

func main() {
	// Initialize database
	log.Println("Initializing database...")
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	log.Println("Database initialized successfully.")
	defer db.Close()

	log.Println("Running migrations...")
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Println("Migrations completed successfully.")

	// Set up HTTP handlers
	handler := handlers.NewHandler(db)

	// Serve static files
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))

	// Set up route handlers
	http.HandleFunc("/", handler.HomeHandler)
	http.HandleFunc("/post/", handler.PostHandler)
	http.HandleFunc("/profile/", handler.ProfileHandler)

	http.HandleFunc("/register", handler.RegisterHandler)
	http.HandleFunc("/login", handler.LoginHandler)
	http.HandleFunc("/logout", handler.LogoutHandler)
	http.HandleFunc("/create-post", handler.CreatePostHandler)
	http.HandleFunc("/edit/", handler.EditPostHandler)
	http.HandleFunc("/delete/", handler.DeletePostHandler)

	http.HandleFunc("/my-posts", middleware.RequireAuth(handler.MyPostsHandler, db))
	http.HandleFunc("/liked-posts", middleware.RequireAuth(handler.LikedPostsHandler, db))

	http.HandleFunc("/like", middleware.RequireAuth(handler.LikePostHandler, db))
	http.HandleFunc("/dislike", middleware.RequireAuth(handler.DislikePostHandler, db))
	http.HandleFunc("/comment", middleware.RequireAuth(handler.CreateCommentHandler, db))
	http.HandleFunc("/like-comment", middleware.RequireAuth(handler.LikeCommentHandler, db))
	http.HandleFunc("/dislike-comment", middleware.RequireAuth(handler.DislikeCommentHandler, db))

	// Create server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: nil, // Use default ServeMux
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s...", port)
		log.Printf("Access the forum at: http://localhost:%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown: ", err)
	}

	log.Println("Server exiting")
}
