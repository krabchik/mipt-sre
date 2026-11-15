# ---- Сбокра ----
FROM golang:1.27.3-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY src/ ./src/

RUN go build -o /app/server ./src

# ---- Запуск ----
FROM alpine:3.20

RUN adduser -D -u 10001 appuser

WORKDIR /app
COPY --from=builder /app/server /app/server

ARG APP_VERSION=v1
ENV APP_VERSION=$APP_VERSION

ENV APP_PORT=8080
EXPOSE $APP_PORT

USER appuser

ENTRYPOINT ["/app/server"]