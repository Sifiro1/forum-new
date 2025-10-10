package main

import (
	"context"
	"forum/internal/database"
	"forum/internal/handlers"
	"forum/internal/middleware"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Инициализация базы данных
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run migrations to create tables and insert default categories
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Println("Migrations completed successfully!")

	// First-version behavior: clear all sessions on startup so everyone is logged out
	log.Println("Clearing all sessions on startup...")
	if _, err := db.Exec("DELETE FROM sessions"); err != nil {
		log.Printf("Failed to clear sessions on startup: %v", err)
	} else {
		log.Println("All sessions cleared on startup")
	}

	// Создаём новый ServeMux
	mux := http.NewServeMux()

	// Инициализация обработчика
	handler := handlers.NewHandler(db)

	// Serve static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))

	// Регистрация маршрутов
	mux.HandleFunc("/home", handler.HomeHandler)
	mux.HandleFunc("/404", handler.Handle404)
	mux.HandleFunc("/400", func(w http.ResponseWriter, r *http.Request) {
		handler.Handle400(w, r, "Bad Request")
	})
	mux.HandleFunc("/post/", handler.PostHandler)
	mux.HandleFunc("/register", handler.RegisterHandler)
	mux.HandleFunc("/login", handler.LoginHandler)
	mux.HandleFunc("/logout", handler.LogoutHandler)
	mux.HandleFunc("/create-post", handler.CreatePostHandler)
	mux.HandleFunc("/filter", handler.FilterByCategoryHandler)
	mux.HandleFunc("/my-posts", middleware.RequireAuth(handler.MyPostsHandler, db))
	mux.HandleFunc("/liked-posts", middleware.RequireAuth(handler.LikedPostsHandler, db))
	mux.HandleFunc("/like-post", middleware.RequireAuth(handler.LikePostHandler, db))
	mux.HandleFunc("/dislike-post", middleware.RequireAuth(handler.DislikePostHandler, db))
	mux.HandleFunc("/create-comment", middleware.RequireAuth(handler.CreateCommentHandler, db))
	mux.HandleFunc("/like-comment", middleware.RequireAuth(handler.LikeCommentHandler, db))
	mux.HandleFunc("/dislike-comment", middleware.RequireAuth(handler.DislikeCommentHandler, db))

	// Добавляем специальный обработчик для главной страницы
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Если путь точно "/", показываем главную страницу
		if r.URL.Path == "/" {
			handler.HomeHandler(w, r)
			return
		}
		// Для всех других путей показываем 404
		handler.Handle404(w, r)
	})

	// Оборачиваем все маршруты сначала в MethodRestrictionMiddleware (403 for non-GET/POST),
	// затем в PanicMiddleware to catch panics.
	finalHandler := handler.PanicMiddleware(handler.MethodRestrictionMiddleware(mux))

	// Создаём сервер
	srv := &http.Server{
		Addr:    ":8080",
		Handler: finalHandler,
	}

	// Запускаем сервер в отдельной горутине
	go func() {
		log.Println("Server starting on port 8080...")
		log.Println("Access the forum at: http://localhost:8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Ожидаем сигнал прерывания для graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Даём серверу 5 секунд на завершение текущих запросов
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown: ", err)
	}

	// Optionally clear all sessions on shutdown if environment variable is set.
	// This is useful for development or if you want to force all users to re-authenticate
	// after a server restart. By default this behavior is disabled.
	if os.Getenv("CLEAR_SESSIONS_ON_SHUTDOWN") == "true" {
		log.Println("CLEAR_SESSIONS_ON_SHUTDOWN is true - clearing sessions table...")
		if _, err := db.Exec("DELETE FROM sessions"); err != nil {
			log.Printf("Failed to clear sessions on shutdown: %v", err)
		} else {
			log.Println("All sessions cleared successfully")
		}
	}

	log.Println("Server exiting")
}
