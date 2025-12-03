# ============================
# 1) Build Stage
# ============================
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum first
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the binary
RUN go build -o server ./cmd/server


# ============================
# 2) Run Stage — small image
# ============================
FROM alpine:3.18

WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 8080
CMD ["./server"]
