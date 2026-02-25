# ---- Build stage ----
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install swag for Swagger generation
RUN go install github.com/swaggo/swag/cmd/swag@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Generate Swagger docs
RUN swag init -g cmd/server/main.go -o docs

RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

# ---- Run stage ----
FROM alpine:3.18

WORKDIR /app

RUN apk --no-cache add ca-certificates tzdata

COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]
