package infra

import (
	"context"
	"fmt"
	"strings"

	deliveryv1 "github.com/eltonfullstack/saga-commerce/ms-delivery/gen/delivery/v1"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/usecase"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type DeliveryGRPCClient struct {
	conn   *grpc.ClientConn
	client deliveryv1.DeliveryServiceClient
}

func NewDeliveryGRPCClient(address string) (*DeliveryGRPCClient, error) {
	if strings.TrimSpace(address) == "" {
		return nil, fmt.Errorf("delivery grpc address is required")
	}

	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		return nil, fmt.Errorf("create delivery grpc connection: %w", err)
	}

	client := deliveryv1.NewDeliveryServiceClient(conn)

	return &DeliveryGRPCClient{
		conn:   conn,
		client: client, // permite executar os métodos definidos no Protobuf.
	}, nil
}

func (c *DeliveryGRPCClient) CreateDelivery(
	ctx context.Context,
	input usecase.CreateDeliveryInput,
) (usecase.CreateDeliveryOutput, error) {

	response, err := c.client.CreateDelivery(
		ctx,
		&deliveryv1.CreateDeliveryRequest{
			OrderId:       input.OrderID,
			RecipientName: input.RecipientName,
			Address:       input.Address,
			City:          input.City,
			State:         input.State,
			PostalCode:    input.PostalCode,
		},
	)

	if err != nil {
		return usecase.CreateDeliveryOutput{}, fmt.Errorf("create delivery; %w", err)
	}

	if response == nil {
		return usecase.CreateDeliveryOutput{}, fmt.Errorf("create delivery: empty response")
	}

	return usecase.CreateDeliveryOutput{
		DeliveryID: response.DeliveryId,
		Status:     response.Status,
	}, nil
}

func (c *DeliveryGRPCClient) GetDelivery(
	ctx context.Context,
	input usecase.GetDeliveryInput,
) (usecase.GetDeliveryOutput, error) {

	response, err := c.client.GetDelivery(
		ctx,
		&deliveryv1.GetDeliveryRequest{
			DeliveryId: input.DeliveryID,
		},
	)

	if err != nil {
		return usecase.GetDeliveryOutput{}, fmt.Errorf("get delivery: %w", err)
	}

	if response == nil {
		return usecase.GetDeliveryOutput{}, fmt.Errorf("get delivery: empty response")
	}

	return usecase.GetDeliveryOutput{
		DeliveryID: response.DeliveryId,
		OrderID:    response.OrderId,
		Status:     response.Status,
	}, nil
}

func (c *DeliveryGRPCClient) Close() error {
	return c.conn.Close()
}
