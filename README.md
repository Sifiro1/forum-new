# Forum - Web Forum Application

A web forum application built with Go, SQLite, and Docker that allows users to communicate through posts and comments.

## Features

- **User Authentication**: Register, login, logout with secure password hashing (bcrypt)
- **Session Management**: Cookie-based sessions with UUID and expiration dates
- **Posts & Comments**: Create posts with multiple categories, comment on posts
- **Likes & Dislikes**: Like or dislike posts and comments (registered users only)
- **Categories**: Organize posts by categories (subforum-like functionality)
- **Filtering**: Filter posts by categories, user's own posts, or liked posts
- **Responsive Design**: Mobile-friendly interface

## Technology Stack

- **Backend**: Go (standard library + allowed packages)
- **Database**: SQLite with proper schema design
- **Frontend**: HTML templates, CSS (no frameworks)
- **Authentication**: bcrypt for password hashing
- **Sessions**: UUID-based session management
- **Containerization**: Docker & Docker Compose

## Allowed Dependencies

- `github.com/mattn/go-sqlite3` - SQLite driver
- `golang.org/x/crypto/bcrypt` - Password hashing
- `github.com/google/uuid` - UUID generation

## Database Schema

The application uses SQLite with the following tables:

- `users` - User accounts and credentials
- `posts` - Forum posts
- `comments` - Comments on posts
- `categories` - Post categories
- `post_categories` - Many-to-many relationship between posts and categories
- `post_likes` - Likes/dislikes for posts
- `comment_likes` - Likes/dislikes for comments
- `sessions` - User sessions

## Установка и запуск

### 🚀 Способ 1: Локальный запуск с помощью Go

1. Убедитесь что у вас установлен Go 1.22 или выше:
```bash
go version
```

2. Клонируйте репозиторий и перейдите в папку:
```bash
cd /path/to/forum
```

3. Установите зависимости:
```bash
go mod tidy
```

4. Запустите проект:
```bash
go run ./cmd/forum
```

5. Откройте браузер и перейдите на **http://localhost:9000**

### 🎯 Способ 2: Запуск с помощью bash скрипта

1. Сделайте скрипт исполняемым (если еще не сделали):
```bash
chmod +x start.sh
```

2. Запустите скрипт:
```bash
./start.sh
```

3. Откройте браузер и перейдите на **http://localhost:9000**

### 🐳 Способ 3: Запуск с Docker

#### Предварительные требования
- Убедитесь что Docker установлен и запущен:
```bash
docker --version
docker-compose --version
```

#### Быстрый запуск с Docker Compose
```bash
docker-compose up --build
```

#### Ручная сборка и запуск Docker
```bash
# Сборка образа
docker build -t forum-app .

# Запуск контейнера
docker run -p 9000:9000 -e PORT=9000 forum-app
```

4. Откройте браузер и перейдите на **http://localhost:9000**

#### Остановка Docker контейнеров
```bash
# Остановка Docker Compose
docker-compose down

# Остановка отдельного контейнера
docker stop <container_id>
```

## Project Structure

```
forum/
├── cmd/forum/           # Application entry point
│   └── main.go
├── internal/            # Private application code
│   ├── database/        # Database connection and migrations
│   ├── handlers/        # HTTP request handlers
│   ├── middleware/      # Authentication middleware
│   └── models/          # Data models
├── web/                 # Web assets
│   ├── static/          # CSS and static files
│   └── templates/       # HTML templates
├── data/                # SQLite database (created at runtime)
├── Dockerfile           # Docker configuration
├── docker-compose.yml   # Docker Compose configuration
└── README.md
```

## API Endpoints

### Public Routes
- `GET /` - Home page with all posts
- `GET /register` - Registration form
- `POST /register` - Process registration
- `GET /login` - Login form
- `POST /login` - Process login
- `GET /logout` - Logout user
- `GET /filter/category?id=<id>` - Filter posts by category

### Protected Routes (Require Authentication)
- `GET /post/create` - Create post form
- `POST /post/create` - Process post creation
- `POST /post/like` - Like a post
- `POST /post/dislike` - Dislike a post
- `POST /comment/create` - Create a comment
- `POST /comment/like` - Like a comment
- `POST /comment/dislike` - Dislike a comment
- `GET /filter/my-posts` - View user's own posts
- `GET /filter/liked-posts` - View user's liked posts

## Features Implementation

### User Registration
- Validates email and username uniqueness
- Encrypts passwords using bcrypt
- Returns appropriate error responses

### Authentication
- Cookie-based sessions with expiration
- UUID session IDs for security
- Middleware protection for sensitive routes

### Posts & Comments
- Rich post creation with multiple category selection
- Threaded comments on posts
- Timestamp tracking for all content

### Likes & Dislikes
- Toggle-based like/dislike system
- Prevents duplicate votes from same user
- Real-time count updates

### Filtering
- Category-based filtering (subforum functionality)
- User-specific post filtering
- Liked posts filtering for registered users

## Security Features

- Password hashing with bcrypt
- Secure session management with UUIDs
- SQL injection prevention with prepared statements
- XSS protection with HTML escaping
- CSRF protection through proper form handling

## Error Handling

- Comprehensive HTTP status code usage
- Graceful error responses
- Database connection error handling
- Session expiration management

## Docker Benefits

- Consistent deployment environment
- Simplified dependency management
- Production-ready containerization
- Volume persistence for database

## Development Guidelines

- Follow Go best practices and project layout
- Use proper error handling throughout
- Implement unit tests for core functionality
- Maintain clean separation of concerns
- Document all public functions and types

## License

This project is for educational purposes.