FROM golang:1.24 AS builder

WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o todo-server .

FROM ubuntu:latest

WORKDIR /app
COPY --from=builder /app/todo-server .
COPY web ./web

ENV TODO_PORT=7540
ENV TODO_DBFILE=/app/scheduler.db

EXPOSE 7540

CMD ["./todo-server"]