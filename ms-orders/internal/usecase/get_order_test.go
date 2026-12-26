package usecase

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/repository"
)

func TestGetOrder(t *testing.T) {
	o := newTestOrder(t)
	t.Run("success", func(t *testing.T) {
		repo := &fakeOrderRepository{found: o}
		got, err := NewGetOrderUseCase(repo).Execute(context.Background(), o.ID().String())
		if err != nil || got.ID() != o.ID() || got.CustomerID() != o.CustomerID() || got.Status() != o.Status() || repo.findCalls != 1 || repo.foundID != o.ID() {
			t.Errorf("order=%+v, calls=%d, foundID=%s, error=%v", got, repo.findCalls, repo.foundID.String(), err)
		}
		gotItems, wantItems := got.Items(), o.Items()
		if len(gotItems) != len(wantItems) {
			t.Fatalf("got %d items, want %d", len(gotItems), len(wantItems))
		}
		for i := range wantItems {
			if gotItems[i] != wantItems[i] {
				t.Errorf("item %d = %+v, want %+v", i, gotItems[i], wantItems[i])
			}
		}
	})
	t.Run("invalid ID", func(t *testing.T) {
		repo := &fakeOrderRepository{}
		_, err := NewGetOrderUseCase(repo).Execute(context.Background(), "invalid")
		if !errors.Is(err, valueobject.ErrInvalidOrderID) || repo.findCalls != 0 {
			t.Errorf("error=%v, find calls=%d", err, repo.findCalls)
		}
	})
	for _, wantErr := range []error{repository.ErrorOrderNotFound, errors.New("database failure")} {
		t.Run(fmt.Sprint(wantErr), func(t *testing.T) {
			repo := &fakeOrderRepository{findErr: wantErr}
			_, err := NewGetOrderUseCase(repo).Execute(context.Background(), o.ID().String())
			if !errors.Is(err, wantErr) || repo.findCalls != 1 {
				t.Errorf("error=%v, find calls=%d", err, repo.findCalls)
			}
		})
	}
}
