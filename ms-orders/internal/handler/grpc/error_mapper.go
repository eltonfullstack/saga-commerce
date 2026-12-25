package handler

import (
	"errors"
	"log"

	orderdomain "github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/order"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/repository"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func MapError(err error) error {
	if err == nil {
		return nil
	}

	isOrderNotFound := errors.Is(err, repository.ErrorOrderNotFound)

	log.Printf(
		"MapError: error=%v | type=%T | isOrderNotFound=%t",
		err,
		err,
		isOrderNotFound,
	)

	switch {
	case errors.Is(err, valueobject.ErrInvalidOrderID):
		return status.Error(codes.InvalidArgument, "invalid order_id")
	case isOrderNotFound:
		return status.Error(codes.NotFound, "order not found")
	case errors.Is(err, orderdomain.ErrInvalidOrderTransition):
		return status.Error(
			codes.FailedPrecondition,
			"invalid order status transition",
		)
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
