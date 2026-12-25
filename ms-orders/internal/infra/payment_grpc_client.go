package infra

import (
	"context"
	"fmt"
	"strings"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/usecase"
	paymentv1 "github.com/eltonfullstack/saga-commerce/ms-payments/gen/payment/v1"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type PaymentGRPCClient struct {
	conn   *grpc.ClientConn
	client paymentv1.PaymentServiceClient
}

func NewPaymentGRPCClient(address string) (*PaymentGRPCClient, error) {
	if strings.TrimSpace(address) == "" {
		return nil, fmt.Errorf("payment gRPC address is required")
	}

	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		return nil, fmt.Errorf("create payment gRPC connection: %w", err)
	}

	client := paymentv1.NewPaymentServiceClient(conn)

	return &PaymentGRPCClient{
		conn:   conn,
		client: client,
	}, nil
}

func (c *PaymentGRPCClient) CreatePayment(
	ctx context.Context,
	input usecase.CreatePaymentInput,
) (usecase.CreatePaymentOutput, error) {
	response, err := c.client.CreatePayment(ctx, &paymentv1.CreatePaymentRequest{
		OrderId:     input.OrderID,
		AmountMinor: input.AmountMinor,
		Currency:    input.Currency,
	})
	if err != nil {
		return usecase.CreatePaymentOutput{}, fmt.Errorf("create payment: %w", err)
	}

	if response == nil {
		return usecase.CreatePaymentOutput{}, fmt.Errorf("create payment: empty response")
	}

	return usecase.CreatePaymentOutput{
		PaymentID: response.PaymentId,
		Status:    response.Status,
	}, nil
}

func (c *PaymentGRPCClient) CancelPayment(
	ctx context.Context,
	input usecase.CancelPaymentInput,
) (bool, error) {
	response, err := c.client.CancelPayment(ctx, &paymentv1.CancelPaymentRequest{
		PaymentId: input.PaymentID,
		Reason:    input.Reason,
	})

	if err != nil {
		return false, fmt.Errorf("cancel payment: %w", err)
	}

	if response == nil {
		return false, fmt.Errorf("cancel payment: empty response")
	}

	return response.Canceled, nil
}

func (c *PaymentGRPCClient) Close() error {
	return c.conn.Close()
}
