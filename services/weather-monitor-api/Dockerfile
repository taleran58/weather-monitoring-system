# Use official Go image as builder
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go.mod/go.sum and download dependencies first
COPY go.mod go.sum ./
RUN go mod download

# Copy all service files
COPY . .

# Build the Go binary
RUN go build -o weather-monitor-api cmd/server/main.go

# Final small image
FROM alpine:3.18

WORKDIR /app
COPY --from=builder /app/weather-monitor-api .

# Expose port
EXPOSE 8080

# Run the binary
CMD ["./weather-monitor-api"]
