package handler

import (
	"context"
	"errors"
	"testing"

	orderv1 "github.com/eltonfullstack/saga-commerce/ms-orders/gen/order/v1"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/order"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/repository"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/usecase"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeOrderRepository struct {
	found       order.Order
	created     order.Order
	updated     order.Order
	createErr   error
	findErr     error
	updateErr   error
	createCalls int
	findCalls   int
	updateCalls int
}

func (r *fakeOrderRepository) Create(_ context.Context, o order.Order) error {
	r.created = o
	r.createCalls++
	return r.createErr
}

func (r *fakeOrderRepository) FindByID(_ context.Context, _ valueobject.OrderID) (order.Order, error) {
	r.findCalls++
	return r.found, r.findErr
}

func (r *fakeOrderRepository) Update(_ context.Context, o order.Order) error {
	r.updated = o
	r.updateCalls++
	return r.updateErr
}

func newTestHandler(repo *fakeOrderRepository) *OrderHandler {
	return NewOrderHandler(
		nil, nil, nil, nil, nil,
		usecase.NewCreateOrderUseCase(repo),
		usecase.NewGetOrderUseCase(repo),
		usecase.NewUpdateOrderUseCase(repo),
	)
}

func newTestOrder(t *testing.T) order.Order {
	t.Helper()
	quantity, err := valueobject.NewQuantity(2)
	if err != nil {
		t.Fatal(err)
	}
	o, err := order.NewOrder(valueobject.NewCustomerID(), []order.OrderItem{
		order.NewOrderItem(valueobject.NewProductID(), quantity),
		order.NewOrderItem(valueobject.NewProductID(), quantity),
	})
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestCreateOrder(t *testing.T) {
	customer := valueobject.NewCustomerID().String()
	product := valueobject.NewProductID().String()
	validItem := &orderv1.OrderItem{ProductId: product, Quantity: 2}
	zeroUUID := "00000000-0000-0000-0000-000000000000"
	tests := []struct {
		name string
		req  *orderv1.CreateOrderRequest
	}{
		{name: "nil request"},
		{name: "missing customer", req: &orderv1.CreateOrderRequest{Items: []*orderv1.OrderItem{validItem}}},
		{name: "missing items", req: &orderv1.CreateOrderRequest{CustomerId: customer}},
		{name: "nil item", req: &orderv1.CreateOrderRequest{CustomerId: customer, Items: []*orderv1.OrderItem{nil}}},
		{name: "missing product", req: &orderv1.CreateOrderRequest{CustomerId: customer, Items: []*orderv1.OrderItem{{Quantity: 1}}}},
		{name: "zero quantity", req: &orderv1.CreateOrderRequest{CustomerId: customer, Items: []*orderv1.OrderItem{{ProductId: product}}}},
		{name: "negative quantity", req: &orderv1.CreateOrderRequest{CustomerId: customer, Items: []*orderv1.OrderItem{{ProductId: product, Quantity: -1}}}},
		{name: "malformed customer", req: &orderv1.CreateOrderRequest{CustomerId: "invalid", Items: []*orderv1.OrderItem{validItem}}},
		{name: "zero customer", req: &orderv1.CreateOrderRequest{CustomerId: zeroUUID, Items: []*orderv1.OrderItem{validItem}}},
		{name: "malformed product", req: &orderv1.CreateOrderRequest{CustomerId: customer, Items: []*orderv1.OrderItem{{ProductId: "invalid", Quantity: 1}}}},
		{name: "zero product", req: &orderv1.CreateOrderRequest{CustomerId: customer, Items: []*orderv1.OrderItem{{ProductId: zeroUUID, Quantity: 1}}}},
		{name: "duplicate product", req: &orderv1.CreateOrderRequest{CustomerId: customer, Items: []*orderv1.OrderItem{validItem, validItem}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeOrderRepository{}
			resp, err := newTestHandler(repo).CreateOrder(context.Background(), tt.req)
			if status.Code(err) != codes.InvalidArgument || resp != nil || repo.createCalls != 0 {
				t.Errorf("response=%v, error=%v, create calls=%d", resp, err, repo.createCalls)
			}
		})
	}
	t.Run("success", func(t *testing.T) {
		repo := &fakeOrderRepository{}
		resp, err := newTestHandler(repo).CreateOrder(context.Background(), &orderv1.CreateOrderRequest{CustomerId: customer, Items: []*orderv1.OrderItem{validItem}})
		if err != nil || resp.GetOrderId() == "" || resp.GetOrderId() != repo.created.ID().String() || resp.GetStatus() != "PENDING" || repo.createCalls != 1 {
			t.Errorf("response=%v, repository=%+v, error=%v", resp, repo, err)
		}
	})
	t.Run("persistence failure", func(t *testing.T) {
		repo := &fakeOrderRepository{createErr: errors.New("database failure")}
		resp, err := newTestHandler(repo).CreateOrder(context.Background(), &orderv1.CreateOrderRequest{CustomerId: customer, Items: []*orderv1.OrderItem{validItem}})
		if status.Code(err) != codes.Internal || resp != nil || repo.createCalls != 1 || status.Convert(err).Message() != "internal server error" {
			t.Errorf("response=%v, error=%v, create calls=%d", resp, err, repo.createCalls)
		}
	})
}

func TestGetOrder(t *testing.T) {
	o := newTestOrder(t)
	t.Run("missing ID", func(t *testing.T) {
		repo := &fakeOrderRepository{}
		resp, err := newTestHandler(repo).GetOrder(context.Background(), &orderv1.GetOrderRequest{})
		if status.Code(err) != codes.InvalidArgument || resp != nil || repo.findCalls != 0 {
			t.Errorf("response=%v, error=%v, find calls=%d", resp, err, repo.findCalls)
		}
	})
	t.Run("success returns items", func(t *testing.T) {
		repo := &fakeOrderRepository{found: o}
		resp, err := newTestHandler(repo).GetOrder(context.Background(), &orderv1.GetOrderRequest{OrderId: o.ID().String()})
		if err != nil {
			t.Fatal(err)
		}
		if resp.GetOrderId() != o.ID().String() || resp.GetCustomerId() != o.CustomerID().String() || resp.GetStatus() != string(o.Status()) || len(resp.GetItems()) != len(o.Items()) {
			t.Fatalf("unexpected response: %v", resp)
		}
		for i, item := range o.Items() {
			if resp.GetItems()[i].GetProductId() != item.ProductID().String() || resp.GetItems()[i].GetQuantity() != item.Quantity().Value() {
				t.Errorf("item %d = %v, want %+v", i, resp.GetItems()[i], item)
			}
		}
	})
	t.Run("invalid ID is mapped", func(t *testing.T) {
		repo := &fakeOrderRepository{}
		_, err := newTestHandler(repo).GetOrder(context.Background(), &orderv1.GetOrderRequest{OrderId: "invalid"})
		if status.Code(err) != codes.InvalidArgument || repo.findCalls != 0 {
			t.Errorf("error=%v, find calls=%d", err, repo.findCalls)
		}
	})
	for _, tt := range []struct {
		name string
		err  error
		code codes.Code
	}{
		{name: "not found", err: repository.ErrorOrderNotFound, code: codes.NotFound},
		{name: "repository failure", err: errors.New("database failure"), code: codes.Internal},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeOrderRepository{findErr: tt.err}
			resp, err := newTestHandler(repo).GetOrder(context.Background(), &orderv1.GetOrderRequest{OrderId: o.ID().String()})
			if status.Code(err) != tt.code || resp != nil || repo.findCalls != 1 {
				t.Errorf("response=%v, error=%v, find calls=%d", resp, err, repo.findCalls)
			}
		})
	}
}

func TestUpdateOrder(t *testing.T) {
	operations := []struct {
		name string
		want string
		run  func(*OrderHandler, context.Context, *orderv1.UpdateOrderRequest) (*orderv1.UpdateOrderResponse, error)
	}{
		{name: "confirm", want: "CONFIRMED", run: (*OrderHandler).ConfirmOrder},
		{name: "cancel", want: "CANCELED", run: (*OrderHandler).CancelOrder},
		{name: "fail", want: "FAILED", run: (*OrderHandler).FailOrder},
	}
	for _, op := range operations {
		t.Run(op.name, func(t *testing.T) {
			t.Run("missing ID", func(t *testing.T) {
				repo := &fakeOrderRepository{}
				resp, err := op.run(newTestHandler(repo), context.Background(), &orderv1.UpdateOrderRequest{})
				if status.Code(err) != codes.InvalidArgument || resp != nil || repo.findCalls != 0 || repo.updateCalls != 0 {
					t.Errorf("response=%v, error=%v, repository=%+v", resp, err, repo)
				}
			})
			t.Run("success", func(t *testing.T) {
				o := newTestOrder(t)
				repo := &fakeOrderRepository{found: o}
				resp, err := op.run(newTestHandler(repo), context.Background(), &orderv1.UpdateOrderRequest{OrderId: o.ID().String()})
				if err != nil || resp.GetOrderId() != o.ID().String() || resp.GetStatus() != op.want || string(repo.updated.Status()) != op.want || repo.updateCalls != 1 {
					t.Errorf("response=%v, error=%v, repository=%+v", resp, err, repo)
				}
			})
			t.Run("invalid ID", func(t *testing.T) {
				repo := &fakeOrderRepository{}
				resp, err := op.run(newTestHandler(repo), context.Background(), &orderv1.UpdateOrderRequest{OrderId: "invalid"})
				if status.Code(err) != codes.InvalidArgument || resp != nil || repo.findCalls != 0 || repo.updateCalls != 0 {
					t.Errorf("response=%v, error=%v, repository=%+v", resp, err, repo)
				}
			})
			t.Run("not found", func(t *testing.T) {
				o := newTestOrder(t)
				repo := &fakeOrderRepository{findErr: repository.ErrorOrderNotFound}
				resp, err := op.run(newTestHandler(repo), context.Background(), &orderv1.UpdateOrderRequest{OrderId: o.ID().String()})
				if status.Code(err) != codes.NotFound || resp != nil || repo.findCalls != 1 || repo.updateCalls != 0 {
					t.Errorf("response=%v, error=%v, repository=%+v", resp, err, repo)
				}
			})
			t.Run("update failure", func(t *testing.T) {
				o := newTestOrder(t)
				repo := &fakeOrderRepository{found: o, updateErr: errors.New("database failure")}
				resp, err := op.run(newTestHandler(repo), context.Background(), &orderv1.UpdateOrderRequest{OrderId: o.ID().String()})
				if status.Code(err) != codes.Internal || resp != nil || repo.updateCalls != 1 {
					t.Errorf("response=%v, error=%v, repository=%+v", resp, err, repo)
				}
			})
			t.Run("invalid transition is mapped", func(t *testing.T) {
				o := newTestOrder(t)
				if err := o.Confirm(); err != nil {
					t.Fatal(err)
				}
				repo := &fakeOrderRepository{found: o}
				resp, err := op.run(newTestHandler(repo), context.Background(), &orderv1.UpdateOrderRequest{OrderId: o.ID().String()})
				if status.Code(err) != codes.FailedPrecondition || resp != nil || repo.updateCalls != 0 {
					t.Errorf("response=%v, error=%v, update calls=%d", resp, err, repo.updateCalls)
				}
			})
		})
	}
}
