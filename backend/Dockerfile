# Build stage. Versinya harus sama dengan baris go di go.mod
FROM golang:1.27.5-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o migrate ./cmd/migrate
RUN CGO_ENABLED=0 GOOS=linux go build -o backup ./cmd/backup

# Final stage: hanya binary dan alat backup, tanpa compiler Go
# Alpine 3.25 tidak lagi menyediakan postgresql16-client
FROM alpine:3.24

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata postgresql16-client

COPY --from=builder /app/main .
COPY --from=builder /app/migrate .
COPY --from=builder /app/backup .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./main"]