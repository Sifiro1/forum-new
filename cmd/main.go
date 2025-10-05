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

	// Оборачиваем все маршруты в PanicMiddleware
	finalHandler := handler.PanicMiddleware(mux)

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

	log.Println("Server exiting")
}
