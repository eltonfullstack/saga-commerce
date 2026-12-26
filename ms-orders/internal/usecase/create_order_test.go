package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/order"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
)

type fakeOrderRepository struct {
	created, updated order.Order
	found            order.Order
	foundID          valueobject.OrderID
	createErr        error
	findErr          error
	updateErr        error
	createCalls      int
	findCalls        int
	updateCalls      int
}

func (r *fakeOrderRepository) Create(_ context.Context, o order.Order) error {
	r.createCalls++
	r.created = o
	return r.createErr
}

func (r *fakeOrderRepository) FindByID(_ context.Context, id valueobject.OrderID) (order.Order, error) {
	r.findCalls++
	r.foundID = id
	return r.found, r.findErr
}

func (r *fakeOrderRepository) Update(_ context.Context, o order.Order) error {
	r.updateCalls++
	r.updated = o
	return r.updateErr
}

func newTestOrder(t *testing.T) order.Order {
	t.Helper()
	quantity, err := valueobject.NewQuantity(2)
	if err != nil {
		t.Fatal(err)
	}
	o, err := order.NewOrder(valueobject.NewCustomerID(), []order.OrderItem{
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
	validItems := []CreateOrderItemInput{{ProductID: product, Quantity: 2}}
	zeroUUID := "00000000-0000-0000-0000-000000000000"
	tests := []struct {
		name     string
		customer string
		items    []CreateOrderItemInput
	}{
		{name: "malformed customer", customer: "invalid", items: validItems},
		{name: "zero customer", customer: zeroUUID, items: validItems},
		{name: "malformed product", customer: customer, items: []CreateOrderItemInput{{ProductID: "invalid", Quantity: 1}}},
		{name: "zero product", customer: customer, items: []CreateOrderItemInput{{ProductID: zeroUUID, Quantity: 1}}},
		{name: "zero quantity", customer: customer, items: []CreateOrderItemInput{{ProductID: product}}},
		{name: "negative quantity", customer: customer, items: []CreateOrderItemInput{{ProductID: product, Quantity: -1}}},
		{name: "no items", customer: customer},
		{name: "duplicate product", customer: customer, items: []CreateOrderItemInput{{ProductID: product, Quantity: 1}, {ProductID: product, Quantity: 2}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeOrderRepository{}
			_, err := NewCreateOrderUseCase(repo).Execute(context.Background(), tt.customer, tt.items)
			if !errors.Is(err, ErrInvalidCreateOrderInput) {
				t.Fatalf("error = %v, want ErrInvalidCreateOrderInput", err)
			}
			if repo.createCalls != 0 {
				t.Errorf("Create called %d times for invalid input", repo.createCalls)
			}
		})
	}
	t.Run("success", func(t *testing.T) {
		repo := &fakeOrderRepository{}
		got, err := NewCreateOrderUseCase(repo).Execute(context.Background(), customer, validItems)
		if err != nil {
			t.Fatal(err)
		}
		if repo.createCalls != 1 || got.ID().IsZero() || repo.created.ID() != got.ID() || got.CustomerID().String() != customer || got.Status() != order.OrderStatusPending || len(got.Items()) != 1 || got.Items()[0].ProductID().String() != product || got.Items()[0].Quantity().Value() != 2 {
			t.Errorf("unexpected result: order=%+v, repository=%+v", got, repo)
		}
	})
	t.Run("success with multiple products", func(t *testing.T) {
		repo := &fakeOrderRepository{}
		input := []CreateOrderItemInput{
			{ProductID: product, Quantity: 2},
			{ProductID: valueobject.NewProductID().String(), Quantity: 3},
		}
		got, err := NewCreateOrderUseCase(repo).Execute(context.Background(), customer, input)
		if err != nil {
			t.Fatal(err)
		}
		if repo.createCalls != 1 || got.ID().IsZero() || repo.created.ID() != got.ID() || got.CustomerID().String() != customer || repo.created.CustomerID() != got.CustomerID() || got.Status() != order.OrderStatusPending || repo.created.Status() != got.Status() {
			t.Fatalf("unexpected result: order=%+v, repository=%+v", got, repo)
		}
		returned, persisted := got.Items(), repo.created.Items()
		if len(returned) != len(input) || len(persisted) != len(input) {
			t.Fatalf("returned %d items and persisted %d, want %d", len(returned), len(persisted), len(input))
		}
		for i, want := range input {
			if returned[i].ID().IsZero() || returned[i].ProductID().String() != want.ProductID || returned[i].Quantity().Value() != want.Quantity || persisted[i] != returned[i] {
				t.Errorf("item %d: returned=%+v, persisted=%+v, input=%+v", i, returned[i], persisted[i], want)
			}
		}
		if returned[0].ID() == returned[1].ID() {
			t.Error("distinct products received the same order item ID")
		}
	})
	t.Run("persistence failure", func(t *testing.T) {
		wantErr := errors.New("persistence failed")
		repo := &fakeOrderRepository{createErr: wantErr}
		got, err := NewCreateOrderUseCase(repo).Execute(context.Background(), customer, validItems)
		if !errors.Is(err, wantErr) || errors.Is(err, ErrInvalidCreateOrderInput) || repo.createCalls != 1 || !got.ID().IsZero() {
			t.Errorf("order=%+v, calls=%d, error=%v", got, repo.createCalls, err)
		}
	})
}
