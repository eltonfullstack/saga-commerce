package usecase

import "context"

type CreatePaymentInput struct {
	OrderID     string
	AmountMinor int64
	Currency    string
}

type CreatePaymentOutput struct {
	PaymentID string
	Status    string
}

type CancelPaymentInput struct {
	PaymentID string
	Reason    string
}

type PaymentGateway interface {
	CreatePayment(
		ctx context.Context,
		input CreatePaymentInput,
	) (CreatePaymentOutput, error)

	CancelPayment(
		ctx context.Context,
		input CancelPaymentInput,
	) (bool, error)
}
