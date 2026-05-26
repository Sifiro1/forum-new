#!/bin/sh
# Build script for Go Forum
# Usage: ./build.sh [start|stop|restart|logs|clean]

set -e

IMAGE_NAME="forum-app"
CONTAINER_NAME="forum-app"

case "$1" in
  stop)
    echo "Stopping containers..."
    docker compose down
    ;;
  restart)
    echo "Restarting containers..."
    docker compose down
    docker compose up -d --build
    echo "Forum is running at http://localhost:8080"
    ;;
  logs)
    docker compose logs -f
    ;;
  clean)
    echo "Stopping containers and removing images..."
    docker compose down
    docker rmi "$IMAGE_NAME" 2>/dev/null || true
    docker system prune -f
    echo "Cleanup complete."
    ;;
  *)
    echo "Building and starting Go Forum..."
    docker compose up -d --build
    echo ""
    echo "Forum is running at http://localhost:8080"
    echo ""
    echo "Available commands:"
    echo "  ./build.sh stop     - Stop containers"
    echo "  ./build.sh restart  - Restart containers"
    echo "  ./build.sh logs     - View logs"
    echo "  ./build.sh clean    - Stop and remove images"
    ;;
esac
