# Dockerfile для форума на Go
# Многоэтапная сборка для оптимизации размера образа

# Stage 1: Сборка приложения
FROM golang:1.22-alpine AS builder

# Устанавливаем необходимые пакеты для CGO (нужно для SQLite)
RUN apk add --no-cache gcc musl-dev sqlite-dev

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем файлы go.mod и go.sum для лучшего кэширования слоев
COPY go.mod go.sum ./

# Загружаем зависимости
RUN go mod download

# Копируем весь исходный код
COPY . .

# Собираем приложение с оптимизациями
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o forum ./cmd/main.go

# Stage 2: Финальный образ
FROM alpine:latest

# Устанавливаем сертификаты для HTTPS запросов и SQLite
RUN apk --no-cache add ca-certificates sqlite

# Создаем пользователя для запуска приложения
RUN adduser -D -s /bin/sh appuser

# Создаем рабочую директорию
WORKDIR /app

# Копируем скомпилированное приложение из builder stage
COPY --from=builder /app/forum .

# Копируем статические файлы и шаблоны
COPY --from=builder /app/static ./static
COPY --from=builder /app/templates ./templates

# Создаем директорию для базы данных
RUN mkdir -p data && chown -R appuser:appuser /app

# Переключаемся на непривилегированного пользователя
USER appuser

# Открываем порт
EXPOSE 8080

# Определяем точку монтирования для базы данных
VOLUME ["/app/data"]

# Проверка здоровья контейнера
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/ || exit 1

# Запускаем приложение
CMD ["./forum"]