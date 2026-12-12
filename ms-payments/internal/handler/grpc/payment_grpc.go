package handler

import (
	"context"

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
	return nil, status.Error(
		codes.Unimplemented,
		"Create payment not implemented",
	)
}

func (h *PaymentHandler) CancelPayment(
	ctx context.Context,
	req *paymentv1.CancelPaymentRequest,
) (*paymentv1.CancelPaymentResponse, error) {
	return nil, status.Error(
		codes.Unimplemented,
		"Cancel payment not implemented",
	)
}
