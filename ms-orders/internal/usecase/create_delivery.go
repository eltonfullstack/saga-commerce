package usecase

import "context"

type CreateDeliveryUseCase struct {
	delivery DeliveryGateway
}

func NewCreateDeliveryUseCase(
	delivery DeliveryGateway,
) *CreateDeliveryUseCase {
	return &CreateDeliveryUseCase{
		delivery: delivery,
	}
}

func (uc *CreateDeliveryUseCase) Execute(
	ctx context.Context,
	input CreateDeliveryInput,
) (CreateDeliveryOutput, error) {
	return uc.delivery.CreateDelivery(ctx, input)
}
