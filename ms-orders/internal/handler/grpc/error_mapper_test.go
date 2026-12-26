package handler

import (
	"errors"
	"fmt"
	"testing"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/order"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestMapError(t *testing.T) {
	tests := []struct {
		name    string
		err     error
		code    codes.Code
		message string
	}{
		{name: "nil", code: codes.OK},
		{name: "invalid ID", err: fmt.Errorf("wrapped: %w", valueobject.ErrInvalidOrderID), code: codes.InvalidArgument, message: "invalid order_id"},
		{name: "not found", err: fmt.Errorf("wrapped: %w", repository.ErrorOrderNotFound), code: codes.NotFound, message: "order not found"},
		{name: "invalid transition", err: fmt.Errorf("wrapped: %w", order.ErrInvalidOrderTransition), code: codes.FailedPrecondition, message: "invalid order status transition"},
		{name: "unknown", err: errors.New("database details"), code: codes.Internal, message: "internal server error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := MapError(tt.err)
			if status.Code(err) != tt.code {
				t.Fatalf("code = %s, want %s (error: %v)", status.Code(err), tt.code, err)
			}
			if tt.err == nil {
				if err != nil {
					t.Errorf("MapError(nil) = %v, want nil", err)
				}
			} else if status.Convert(err).Message() != tt.message {
				t.Errorf("message = %q, want %q", status.Convert(err).Message(), tt.message)
			}
		})
	}
}
