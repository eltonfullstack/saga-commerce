package usecase

import "context"

type CreatePaymentUseCase struct {
	payment PaymentGateway
}

func NewCreatePaymentUseCase(payment PaymentGateway) *CreatePaymentUseCase {
	return &CreatePaymentUseCase{
		payment: payment,
	}
}

func (uc *CreatePaymentUseCase) Execute(
	ctx context.Context,
	input CreatePaymentInput,
) (CreatePaymentOutput, error) {
	return uc.payment.CreatePayment(ctx, input)
}
