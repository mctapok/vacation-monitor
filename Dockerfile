# Этап 1: Сборка приложения
FROM golang:1.21-alpine AS builder

# Устанавливаем необходимые пакеты
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# Копируем файлы зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o vacation-monitor .

# Этап 2: Финальный образ
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

# Устанавливаем часовой пояс
ENV TZ=Europe/Moscow

WORKDIR /app

# Копируем скомпилированный бинарник
COPY --from=builder /app/vacation-monitor .

# Копируем шаблоны и статику
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

# Создаем папку для базы данных
RUN mkdir -p /app/data

# Создаем entrypoint скрипт
COPY scripts/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

EXPOSE 8080

ENTRYPOINT ["/entrypoint.sh"]