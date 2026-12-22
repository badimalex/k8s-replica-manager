# --- Этап 1: Сборка (Builder) ---
FROM golang:1.27-alpine AS builder

# Устанавливаем рабочую директорию
WORKDIR /app

# Сначала копируем файлы зависимостей для эффективного кэширования слоёв Docker
COPY go.mod go.sum ./
RUN go mod download

# Копируем остальной исходный код
COPY . .

# Собираем статически слинкованный бинарный файл (без зависимости от glibc)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/teleport-api .

# --- Этап 2: Финальный образ (Runtime) ---
FROM alpine:3.20

# Добавляем корневые сертификаты (нужны для HTTPS-запросов, например, к API Kubernetes)
RUN apk --no-cache add ca-certificates

# Создаём непривилегированного пользователя для безопасности в Kubernetes
RUN adduser -D -g '' appuser
USER appuser

WORKDIR /app

# Копируем ТОЛЬКО скомпилированный бинарник из этапа сборки
COPY --from=builder /app/teleport-api .

# Указываем порт, который слушает приложение (при необходимости измените)
EXPOSE 8080

# Запускаем сервис
CMD ["./teleport-api"]
