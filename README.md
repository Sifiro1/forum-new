# Forum - Web Forum Application

A web forum application built with Go, SQLite, and Docker for developers to discuss programming languages and technologies.

## Features

- **User Authentication**: Register, login, logout with secure password hashing (bcrypt)
- **Session Management**: Cookie-based sessions with UUID and expiration dates
- **Posts & Comments**: Create posts with multiple categories, comment on posts (registered users only)
- **Likes & Dislikes**: Like or dislike posts and comments (registered users only)
- **Categories**: Programming language and technology categories
- **Filtering**: Filter posts by categories, user's own posts, or liked posts
- **Email Validation**: Format check, Cyrillic detection, `@` symbol check, domain whitelist
- **Category Validation**: Server-side check that submitted category IDs exist in the database
- **Responsive Design**: Mobile-friendly interface with orange/black color theme

## Technology Stack

- **Backend**: Go (standard library + allowed packages)
- **Database**: SQLite with proper schema design
- **Frontend**: HTML templates, CSS (no frameworks)
- **Authentication**: bcrypt for password hashing
- **Sessions**: UUID-based session management
- **Containerization**: Docker & Docker Compose

## Dependencies

- `github.com/mattn/go-sqlite3` - SQLite driver
- `golang.org/x/crypto` - Password hashing

## Categories

The forum includes the following programming categories:

| Category | Description |
|---|---|
| Go | Goroutines, channels, performance and the Go ecosystem |
| Python | Backend, data science, automation and machine learning |
| JavaScript | TypeScript, Node.js and frontend frameworks |
| Rust | Systems programming, memory safety and performance |
| Java | Spring, JVM and enterprise development |
| C / C++ | Low-level programming, systems and game development |
| Databases | SQL, NoSQL, schema design and query optimization |
| DevOps & Cloud | Docker, Kubernetes, CI/CD, AWS, GCP, Azure |
| Algorithms | Data structures, algorithms and interview preparation |
| Questions & Help | General programming questions |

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

## Installation and Running

### 🚀 Option 1: Local Run with Go

1. Ensure you have Go 1.22 or higher installed:
```bash
go version
```

2. Clone the repository and navigate to the folder:
```bash
cd /path/to/forum
```

3. Install dependencies:
```bash
go mod tidy
```

4. Run the project:
```bash
go run ./cmd/main.go
```

5. Open your browser and navigate to **http://localhost:8080**

> **Note:** If you need to reset the database (e.g. after changing categories), delete `data/forum.db` before starting:
> ```bash
> rm data/forum.db && go run ./cmd/main.go
> ```

### 🐳 Option 2: Docker Deployment

#### Prerequisites
- Ensure Docker and Docker Compose are installed:
```bash
docker --version
docker compose --version
```

#### Quick Start with build.sh script
```bash
chmod +x build.sh

./build.sh          # build and start
./build.sh stop     # stop containers
./build.sh restart  # restart containers
./build.sh logs     # view logs
./build.sh clean    # stop and remove images
```

Open your browser and navigate to **http://localhost:8080**

#### Manual Docker Compose
```bash
# Start services
docker compose up -d --build

# Stop services
docker compose down

# View logs
docker compose logs -f

# Rebuild without cache
docker compose build --no-cache
```

**Manual Docker commands:**
```bash
# Container status
docker ps

# Resource usage
docker stats

# Enter container for debugging
docker exec -it forum-container /bin/sh

# Health check
docker inspect forum-container | grep Health -A 10
```

#### Data Management

```bash
# List volumes
docker volume ls

# Inspect data volume
docker volume inspect forum_data

# Backup database
docker run --rm -v forum_data:/data -v $(pwd):/backup alpine tar czf /backup/forum_backup.tar.gz -C /data .

# Restore from backup
docker run --rm -v forum_data:/data -v $(pwd):/backup alpine tar xzf /backup/forum_backup.tar.gz -C /data
```

## Docker Configuration

### Docker Files

- **`Dockerfile`** - Multi-stage build for optimized image
- **`docker-compose.yml`** - Container orchestration configuration

### Docker Features

- **Multi-stage build**: Reduced final image size (~46MB)
- **Static compilation**: CGO with static libraries for SQLite
- **Security**: Runs as non-privileged user
- **Health checks**: Automatic container health monitoring
- **Volume persistence**: Persistent database storage
- **Graceful shutdown**: Proper application termination

### Technical Details

- **Base image**: Alpine Linux for minimal size
- **Go version**: 1.22 with full feature support
- **Port**: 8080 (configurable via docker-compose)
- **Database**: SQLite in persistent volume
- **Restart policy**: unless-stopped for automatic restart

## Docker Troubleshooting

### Common Docker Credential Issues

If you encounter the following error during `docker compose build`:

```
failed to solve: error getting credentials - err: exec: "docker-credential-desktop": executable file not found in $PATH, out: ``
```

**Solution:**

```bash
# Step 1: Pre-pull required images
docker pull golang:1.22-alpine
docker pull alpine:latest

# Step 2: Build manually
docker build -t myapp .

# Step 3: Run
docker run -it --rm -p 8080:8080 --name forum-site myapp
```

Press `CTRL + C` to stop. The `--rm` flag automatically removes the container on exit.

#### Verification Commands

```bash
docker ps -a       # check containers
docker images      # check images
docker system df   # check unused objects
```

## Project Structure

```
forum/
├── cmd/
│   └── main.go                  # Application entry point
├── internal/
│   ├── database/                # Database layer (split by responsibility)
│   │   ├── db.go                # InitDB, RunMigrations
│   │   ├── schema.go            # Table definitions and seed data
│   │   ├── users.go             # User queries
│   │   ├── posts.go             # Post queries
│   │   ├── categories.go        # Category queries
│   │   ├── comments.go          # Comment queries
│   │   ├── likes.go             # Like/dislike queries
│   │   └── sessions.go          # Session queries
│   ├── handlers/                # HTTP request handlers
│   │   ├── handlers.go          # Auth, home, post, comment handlers
│   │   └── post.go              # Additional post handlers
│   ├── middleware/              # Authentication middleware
│   ├── models/                  # Data models
│   └── utils/
│       ├── helpers.go           # Helper utilities
│       └── helpers_test.go      # Unit tests (30 test cases)
├── static/
│   ├── style.css                # Orange/black color theme
│   ├── notifications.js         # Toast notifications
│   └── images/                  # Static images
├── templates/                   # HTML templates
│   └── *.html                   # Page templates
├── data/                        # SQLite database (created at runtime)
├── build.sh                     # Docker build/manage script
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

## API Endpoints

### Public Routes
- `GET /` or `GET /home` - Home page with all posts
- `GET /register` - Registration form
- `POST /register` - Process registration
- `GET /login` - Login form
- `POST /login` - Process login
- `GET /logout` - Logout user
- `GET /filter` - Filter posts by category
- `GET /post/{id}` - View specific post

### Protected Routes (Require Authentication)
- `GET /create-post` - Create post form
- `POST /create-post` - Process post creation
- `POST /like-post` - Like a post
- `POST /dislike-post` - Dislike a post
- `POST /create-comment` - Create a comment
- `POST /like-comment` - Like a comment
- `POST /dislike-comment` - Dislike a comment
- `GET /my-posts` - View user's own posts
- `GET /liked-posts` - View user's liked posts

## Features Implementation

### User Registration & Authentication
- Email validation: format, `@` symbol, Cyrillic characters, domain whitelist
- Allowed email domains: gmail.com, mail.ru, yahoo.com, hotmail.com, outlook.com, icloud.com, yandex.ru, protonmail.com and others
- Email and username uniqueness check against the database
- Password encryption using bcrypt
- Cookie-based session management with UUID
- Session expiration handling
- Middleware protection for authenticated routes

### Posts & Comments System
- Multi-category post creation
- Server-side validation that category IDs exist in the database (prevents manipulation via browser DevTools)
- Threaded comment system
- Timestamp tracking
- User association for content

### Voting System
- Like/dislike functionality for posts and comments
- Toggle-based voting (prevents duplicate votes)
- Real-time vote count updates
- User-specific vote tracking

### Content Filtering
- Category-based filtering
- User-specific post filtering (my posts)
- Liked posts filtering for registered users

## Security Features

- **Password Security**: bcrypt hashing with salt
- **Session Security**: UUID-based session IDs with expiration
- **SQL Injection Prevention**: Prepared statements throughout
- **XSS Protection**: HTML escaping in templates
- **Authentication Middleware**: Route protection for sensitive endpoints
- **Input Validation**: Email format, Cyrillic, domain whitelist, category ID existence check

## Error Handling

- HTTP status codes: 400, 404, 500 with custom error pages
- Graceful database error handling
- Session expiration management
- Input validation and sanitization
- Invalid category ID detection (tampered form values)

## Testing

Unit tests cover validation logic, helper functions and error detection:

```bash
go test ./internal/utils/ -v
```

Test coverage includes:
- `ValidatePostData` — empty, short, long title/content, whitespace
- `ValidateCommentData` — empty, too long, whitespace
- `IsForeignKeyConstraintError` — true, false, nil
- `contains`, `add`, `sub`, `truncate`, `initials`, `formatTime`, `IsValidURL`

## License

This project is for educational purposes.
