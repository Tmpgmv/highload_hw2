# Этап сборки приложения
FROM golang:1.26.8 AS builder

WORKDIR /app

# Загружаем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Компилируем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -o go-microservice .

# Этап запуска приложения
FROM debian:bookworm-slim

WORKDIR /app

# Копируем исполняемый файл
COPY --from=builder /app/go-microservice .

# Порт HTTP-сервера
EXPOSE 8080

# Запускаем приложение
CMD ["./go-microservice"]