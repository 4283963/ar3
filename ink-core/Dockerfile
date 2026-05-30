FROM golang:1.21-alpine

WORKDIR /app

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .

RUN go build -o ink-core cmd/main.go

EXPOSE 8080

CMD ["./ink-core", "-db-host", "${DB_HOST}", "-db-port", "${DB_PORT}", "-db-user", "${DB_USER}", "-db-pass", "${DB_PASS}", "-db-name", "${DB_NAME}", "-addr", ":8080"]
