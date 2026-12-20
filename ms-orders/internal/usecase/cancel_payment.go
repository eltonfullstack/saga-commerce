package usecase

import "context"

type CancelPaymentUseCase struct {
	payment PaymentGateway
}

func NewCancelPaymentUseCase(payment PaymentGateway) *CancelPaymentUseCase {
	return &CancelPaymentUseCase{
		payment: payment,
	}
}

func (uc *CancelPaymentUseCase) Execute(
	ctx context.Context,
	input CancelPaymentInput,
) (bool, error) {
	return uc.payment.CancelPayment(ctx, input)
}
