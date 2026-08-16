# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /todo-api ./cmd/server

FROM alpine:3.22

RUN addgroup -S app && adduser -S -G app app
WORKDIR /app

COPY --from=builder /todo-api /usr/local/bin/todo-api
RUN mkdir -p /app/data && chown -R app:app /app

USER app

ENV PORT=8080
ENV DB_PATH=/app/data/todo.db

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/todo-api"]
