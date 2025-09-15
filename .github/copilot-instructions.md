<!-- Use this file to provide workspace-specific custom instructions to Copilot. For more details, visit https://code.visualstudio.com/docs/copilot/copilot-customization#_use-a-githubcopilotinstructionsmd-file -->

# Web Forum Project - Copilot Instructions

This is a Go web forum application with the following requirements:
- SQLite database for data storage
- User authentication with cookies and sessions
- Posts and comments system
- Categories and filtering
- Likes/dislikes functionality
- Docker containerization
- Only standard Go packages plus sqlite3, bcrypt, and uuid

## Project Structure
- `/cmd/forum/` - Main application entry point
- `/internal/` - Private application code
- `/internal/handlers/` - HTTP handlers
- `/internal/models/` - Database models
- `/internal/middleware/` - Authentication and other middleware
- `/internal/database/` - Database connection and migrations
- `/web/` - Static files (CSS, JS, HTML templates)
- `/migrations/` - SQL migration files
- `Dockerfile` and `docker-compose.yml` - Container configuration

## Development Guidelines
- Use standard Go project layout
- Implement proper error handling
- Use bcrypt for password hashing
- Implement UUID for session management
- Follow RESTful API principles where applicable
- Write unit tests for core functionality

## Completed Steps
- [x] Verify that the copilot-instructions.md file in the .github directory is created
- [x] Project scaffolding with Go modules and directory structure
- [x] Database schema with SQLite migrations
- [x] User authentication with bcrypt password hashing
- [x] Session management with UUID and cookies
- [x] Posts and comments functionality
- [x] Categories and post-category associations
- [x] Likes/dislikes system for posts and comments
- [x] Filtering by categories, user posts, and liked posts
- [x] Docker containerization with Dockerfile and docker-compose
- [x] Unit tests for database functionality
- [x] Build verification and server startup testing

## Usage Instructions
1. Build and run locally: `go build -o forum ./cmd/forum && ./forum`
2. Build with Docker: `docker build -t forum .`
3. Run with Docker Compose: `docker-compose up --build`
4. Access at http://localhost:8080

## Testing
- Run tests: `go test ./...`
- Database tests: `go test ./internal/database -v`