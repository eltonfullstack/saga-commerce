
FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY ms-orders/go.mod ms-orders/go.sum ./ms-orders/
COPY ms-inventory/go.mod ms-inventory/go.sum ./ms-inventory/
COPY ms-payments/go.mod ms-payments/go.sum ./ms-payments/
COPY ms-delivery/go.mod ms-delivery/go.sum ./ms-delivery/

WORKDIR /app/ms-orders

RUN go mod download

COPY ms-orders/ ./
COPY ms-inventory/ /app/ms-inventory/
COPY ms-payments/ /app/ms-payments/
COPY ms-delivery/ /app/ms-delivery/

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o server ./cmd/grpc

FROM alpine:3.22

RUN apk --no-cache add ca-certificates

WORKDIR /app

RUN addgroup -S app && adduser -S -G app app

COPY --from=builder --chown=app:app /app/ms-orders/server .

USER app

ENTRYPOINT ["./server"]
