FROM golang:1.25-alpine AS build

RUN apk add --no-cache gcc musl-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY backend/ ./backend/
RUN CGO_ENABLED=1 go build -o server ./backend/cmd/server

FROM alpine:latest

RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=build /app/server .
COPY backend/internal/db/migrations/sqlite ./migrations/sqlite

RUN mkdir -p data uploads

ENV DB_PATH=/app/data/social-network.db
ENV MIGRATIONS_PATH=/app/migrations/sqlite

VOLUME ["/app/data", "/app/uploads"]
EXPOSE 8080

CMD ["./server"]
