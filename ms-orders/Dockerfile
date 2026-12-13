# Stage 1: Build
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Copy module definitions
COPY ms-orders/go.mod ms-orders/go.sum ./ms-orders/
COPY ms-inventory/go.mod ms-inventory/go.sum ./ms-inventory/

# Download dependencies
WORKDIR /app/ms-orders

RUN go mod download

# Copy source code
COPY ms-orders/ ./
COPY ms-inventory/ /app/ms-inventory/

# Build
RUN CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags="-s -w" \
    -o server \
    ./cmd/grpc

# Stage 2: Runtime
FROM alpine:3.22

RUN apk --no-cache add ca-certificates

WORKDIR /app

RUN addgroup -S app && adduser -S -G app app

COPY --from=builder --chown=app:app /app/ms-orders/server .

USER app

ENTRYPOINT ["./server"]
