# Этап 1: сборка приложения
FROM golang:1.25-alpine AS builder

# Устанавливаем git (нужен для go mod download)
RUN apk add --no-cache git

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем модульные файлы
COPY go.mod go.sum ./

# Скачиваем зависимости
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# Этап 2: финальный образ (минимальный)
FROM alpine:latest

# Устанавливаем ca-certificates (для HTTPS)
RUN apk --no-cache add ca-certificates

# Устанавливаем рабочую директорию
WORKDIR /root/

# Копируем бинарник из этапа builder
COPY --from=builder /app/server .

# Порт, который слушает сервер
EXPOSE 8080

# Запуск приложения
CMD ["./server"]