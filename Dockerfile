# Этап сборки (builder)
FROM golang:1.21-alpine AS builder

# Устанавливаем зависимости для сборки (если нужны)
RUN apk add --no-cache git ca-certificates tzdata

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем файлы модулей для кэширования зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь исходный код
COPY . .

# Собираем приложение с оптимизациями
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server ./server

# Финальный этап - минимальный образ
FROM alpine:3.18

# Устанавливаем зависимости для runtime
RUN apk add --no-cache ca-certificates tzdata

# Создаем непривилегированного пользователя для безопасности
RUN adduser -D -g '' appuser

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем бинарник из этапа builder
COPY --from=builder --chown=appuser:appuser /app/server /app/server

#Копируем файлы миграций и конфигов
COPY --chown=appuser:appuser migrations/ ./migrations/
COPY --chown=appuser:appuser config/ ./config/

USER appuser

# Экспонируем порт
EXPOSE 9090

# Переменные окружения по умолчанию
ENV APP_ENV=production \
    DB_HOST=postgres \
    DB_PORT=5432 \
    DB_NAME=postgres \
    DB_USER=postgres \
    DB_PASSWORD=0000

# запуск
CMD ["/app/server"]