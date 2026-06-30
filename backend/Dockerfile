# Build stage
FROM golang:alpine AS builder

# Install build dependencies for CGO (required by mattn/go-sqlite3)
RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Enable CGO for sqlite3 to work
ENV CGO_ENABLED=1

RUN go build -ldflags="-w -s" -o server .

# Run stage
FROM alpine:3.19

RUN apk add --no-cache ca-certificates sqlite

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/pkg/db/migrations/sqlite ./pkg/db/migrations/sqlite

# Expose server port
EXPOSE 8080

CMD ["./server"]
