package usecase

import "context"

type CreateDeliveryInput struct {
	OrderID       string
	RecipientName string
	Address       string
	City          string
	State         string
	PostalCode    string
}

type CreateDeliveryOutput struct {
	DeliveryID string
	Status     string
}

type GetDeliveryInput struct {
	DeliveryID string
}

type GetDeliveryOutput struct {
	DeliveryID string
	OrderID    string
	Status     string
}

type DeliveryGateway interface {
	CreateDelivery(
		ctx context.Context,
		input CreateDeliveryInput,
	) (CreateDeliveryOutput, error)

	GetDelivery(
		ctx context.Context,
		input GetDeliveryInput,
	) (GetDeliveryOutput, error)
}
