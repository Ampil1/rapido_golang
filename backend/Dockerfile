# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy dependency files first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/rapido-backend .

# Run stage
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app

COPY --from=builder /app/rapido-backend .

# Defaults (override with env or docker-compose)
ENV PORT=8080
EXPOSE 8080

CMD ["./rapido-backend"]
