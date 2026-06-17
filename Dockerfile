FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /todo-server .

FROM alpine:latest

WORKDIR /app

ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db

COPY --from=builder /todo-server /app/todo-server
COPY web /app/web

VOLUME ["/data"]
EXPOSE 7540

ENTRYPOINT ["/app/todo-server"]
