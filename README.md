# Forum - Web Forum Application

A web forum application built with Go, SQLite, and Docker that allows users to communicate through posts and comments.

## Features

- **User Authentication**: Register, login, logout with secure password hashing (bcrypt)
- **Session Management**: Cookie-based sessions with UUID and expiration dates
- **Posts & Comments**: Create posts with multiple categories, comment on posts (registered users only)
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

## Dependencies

- `github.com/mattn/go-sqlite3` - SQLite driver
- `golang.org/x/crypto` - Password hashing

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

### 🐳 Option 2: Docker Deployment

#### Prerequisites
- Ensure Docker and Docker Compose are installed:
```bash
docker --version
docker compose --version
```

#### Quick Start Options
```bash
docker compose up -d --build
```

Open your browser and navigate to **http://localhost:8080**


#### Docker Management

**Using Docker Compose:**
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
- **`build.sh`** - Automated Docker management script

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

If you encounter the following errors during `docker compose build`:

```
[+] Building 1.0s (4/4) FINISHED
 => [internal] load local bake definitions                                                                                                                                          0.0s
 => => reading from stdin 487B                                                                                                                                                      0.0s
 => [internal] load build definition from Dockerfile                                                                                                                                0.0s
 => => transferring dockerfile: 2.25kB                                                                                                                                              0.0s
 => ERROR [internal] load metadata for docker.io/library/alpine:latest                                                                                                              0.7s
 => ERROR [internal] load metadata for docker.io/library/golang:1.22-alpine                                                                                                         0.7s
------
 > [internal] load metadata for docker.io/library/alpine:latest:
------
------
 > [internal] load metadata for docker.io/library/golang:1.22-alpine:
------
failed to solve: error getting credentials - err: exec: "docker-credential-desktop": executable file not found in $PATH, out: ``
```

This error typically occurs in educational environments or on shared computers where Docker Desktop configuration cannot be modified. The issue is related to Docker trying to authenticate with Docker Hub but not finding the credential helper.

#### Solution for Educational/Restricted Environments

**Step 1: Pre-pull required images**
```bash
docker pull golang:1.22-alpine
docker pull alpine:latest
```

**Step 2: Build the application manually**
```bash
docker build -t myapp .
```

**Step 3: Run the container**
```bash
docker run -it --rm -p 8080:8080 --name forum-site myapp
```

**Step 4: Stop the server**
- Simply press `CTRL + C` in the terminal
- The container will be automatically removed due to the `--rm` flag

#### Docker Cleanup Explanation

The commands above use `--rm` flag and `CTRL + C` shutdown method which automatically handles the Docker cleanup process. This addresses the question "Does the project have no unused objects in docker?" as described in the [Docker Pruning Documentation](https://docs.docker.com/engine/manage-resources/pruning/).

The `--rm` flag ensures:
- Automatic container removal when stopped
- No unused container objects left behind
- Clean Docker environment without manual cleanup

Then access the application at `http://localhost:3000`

#### Verification Commands

Check if the container exists (running or stopped):
```bash
docker ps -a
```

Check Docker images:
```bash
docker images
```

Check for any unused Docker objects:
```bash
docker system df
```

## Project Structure

```
forum/
├── cmd/
│   └── main.go              # Application entry point
├── internal/                # Private application code
│   ├── config/              # Configuration management
│   ├── database/            # Database connection and migrations
│   ├── handlers/            # HTTP request handlers
│   ├── middleware/          # Authentication middleware
│   ├── models/              # Data models
│   └── utils/               # Helper utilities
├── static/                  # Web assets
│   ├── style.css            # Styling
│   ├── notifications.js     # JavaScript
│   └── images/              # Static images
├── templates/               # HTML templates
│   └── *.html               # Page templates
├── data/                    # SQLite database (created at runtime)
├── Dockerfile               # Docker configuration
├── docker-compose.yml       # Docker Compose configuration
├── go.mod                   # Go module dependencies
├── go.sum                   # Go module checksums
└── README.md                # Project documentation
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
- Email and username uniqueness validation
- Password encryption using bcrypt
- Cookie-based session management with UUID
- Session expiration handling
- Middleware protection for authenticated routes

### Posts & Comments System
- Multi-category post creation
- Rich content support
- Threaded comment system
- Timestamp tracking
- User association for content

### Voting System
- Like/dislike functionality for posts and comments
- Toggle-based voting (prevent duplicate votes)
- Real-time vote count updates
- User-specific vote tracking

### Content Filtering
- Category-based filtering (subforum functionality)
- User-specific post filtering (my posts)
- Liked posts filtering for registered users
- Dynamic content loading

## Security Features

- **Password Security**: bcrypt hashing with salt
- **Session Security**: UUID-based session IDs with expiration
- **SQL Injection Prevention**: Prepared statements throughout
- **XSS Protection**: HTML escaping in templates
- **CSRF Protection**: Proper form handling and validation
- **Authentication Middleware**: Route protection for sensitive endpoints

## Error Handling

- Comprehensive HTTP status code usage (400, 404, 500)
- Custom error pages with proper styling
- Graceful database error handling
- Session expiration management
- Input validation and sanitization

## Development Guidelines

- Follow Go best practices and standard project layout
- Use proper error handling throughout the application
- Implement comprehensive logging for debugging
- Maintain clean separation of concerns
- Use dependency injection for better testability
- Document all public functions and types

## License

This project is for educational purposes.