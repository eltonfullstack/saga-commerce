# Stage 1: Build
FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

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

COPY --from=builder --chown=app:app /app/server . 

USER app

ENTRYPOINT [ "./server" ]