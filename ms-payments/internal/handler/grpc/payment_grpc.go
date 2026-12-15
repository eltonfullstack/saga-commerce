package handler

import (
	"context"
	"fmt"
	"log"

	paymentv1 "github.com/eltonfullstack/saga-commerce/ms-payments/gen/payment/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PaymentHandler struct {
	paymentv1.UnimplementedPaymentServiceServer
}

func NewPaymentHandler() *PaymentHandler {
	return &PaymentHandler{}
}

func (h *PaymentHandler) CreatePayment(
	ctx context.Context,
	req *paymentv1.CreatePaymentRequest,
) (*paymentv1.CreatePaymentResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request is required",
		)
	}

	if req.GetOrderId() == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"order_id is required",
		)
	}

	if req.GetAmountMinor() <= 0 {
		return nil, status.Error(
			codes.InvalidArgument,
			"amount_minor must be greater than zero",
		)
	}

	if req.GetCurrency() == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"currency is required",
		)
	}

	paymentID := fmt.Sprintf("payment-%s", req.GetOrderId())

	log.Printf(
		"[Payments] Creating payment | Order: %s | Amount: %d | Currency: %s",
		req.GetOrderId(),
		req.GetAmountMinor(),
		req.GetCurrency(),
	)

	return &paymentv1.CreatePaymentResponse{
		PaymentId: paymentID,
		Status:    "PENDING",
	}, nil
}

func (h *PaymentHandler) CancelPayment(
	ctx context.Context,
	req *paymentv1.CancelPaymentRequest,
) (*paymentv1.CancelPaymentResponse, error) {
	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request is required",
		)
	}

	if req.GetPaymentId() == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"payment_id is required",
		)
	}

	log.Printf(
		"[Payments] Canceling payment | Payment: %s | Reason: %s",
		req.GetPaymentId(),
		req.GetReason(),
	)

	return &paymentv1.CancelPaymentResponse{
		Canceled: true,
	}, nil
}
