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
	http.HandleFunc("/register", handler.RegisterHandler)
	http.HandleFunc("/login", handler.LoginHandler)
	http.HandleFunc("/logout", handler.LogoutHandler)
	http.HandleFunc("/create", handler.CreatePostHandler)
	http.HandleFunc("/like", handler.LikePostHandler)
	http.HandleFunc("/dislike", handler.DislikePostHandler)
	http.HandleFunc("/comment", handler.CreateCommentHandler)
	http.HandleFunc("/like-comment", handler.LikeCommentHandler)
	http.HandleFunc("/dislike-comment", handler.DislikeCommentHandler)
	http.HandleFunc("/filter", handler.FilterByCategoryHandler)
	http.HandleFunc("/my-posts", handler.MyPostsHandler)
	http.HandleFunc("/liked-posts", handler.LikedPostsHandler)
	http.HandleFunc("/post/", handler.PostHandler)
	http.HandleFunc("/profile/", handler.ProfileHandler)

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
