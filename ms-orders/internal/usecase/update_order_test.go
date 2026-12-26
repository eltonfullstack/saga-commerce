package usecase

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/order"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/domain/valueobject"
	"github.com/eltonfullstack/saga-commerce/ms-orders/internal/repository"
)

func TestUpdateOrder(t *testing.T) {
	operations := []struct {
		name string
		want order.OrderStatus
		run  func(*UpdateOrderUseCase, context.Context, string) error
	}{
		{name: "confirm", want: order.OrderStatusConfirmed, run: (*UpdateOrderUseCase).Confirm},
		{name: "cancel", want: order.OrderStatusCanceled, run: (*UpdateOrderUseCase).Cancel},
		{name: "fail", want: order.OrderStatusFailed, run: (*UpdateOrderUseCase).Fail},
	}
	for _, op := range operations {
		t.Run(op.name, func(t *testing.T) {
			o := newTestOrder(t)
			t.Run("success", func(t *testing.T) {
				repo := &fakeOrderRepository{found: o}
				err := op.run(NewUpdateOrderUseCase(repo), context.Background(), o.ID().String())
				if err != nil || repo.findCalls != 1 || repo.foundID != o.ID() || repo.updateCalls != 1 || repo.updated.ID() != o.ID() || repo.updated.Status() != op.want {
					t.Errorf("repository=%+v, error=%v", repo, err)
				}
			})
			t.Run("invalid ID", func(t *testing.T) {
				repo := &fakeOrderRepository{}
				err := op.run(NewUpdateOrderUseCase(repo), context.Background(), "invalid")
				if !errors.Is(err, valueobject.ErrInvalidOrderID) || repo.findCalls != 0 || repo.updateCalls != 0 {
					t.Errorf("repository=%+v, error=%v", repo, err)
				}
			})
			for _, wantErr := range []error{repository.ErrorOrderNotFound, errors.New("database failure")} {
				t.Run(fmt.Sprintf("find %v", wantErr), func(t *testing.T) {
					repo := &fakeOrderRepository{findErr: wantErr}
					err := op.run(NewUpdateOrderUseCase(repo), context.Background(), o.ID().String())
					if !errors.Is(err, wantErr) || repo.findCalls != 1 || repo.updateCalls != 0 {
						t.Errorf("repository=%+v, error=%v", repo, err)
					}
				})
			}
			t.Run("invalid transition", func(t *testing.T) {
				finished := o
				if err := finished.Confirm(); err != nil {
					t.Fatal(err)
				}
				repo := &fakeOrderRepository{found: finished}
				err := op.run(NewUpdateOrderUseCase(repo), context.Background(), o.ID().String())
				if !errors.Is(err, order.ErrInvalidOrderTransition) || repo.findCalls != 1 || repo.updateCalls != 0 {
					t.Errorf("repository=%+v, error=%v", repo, err)
				}
			})
			t.Run("update failure", func(t *testing.T) {
				wantErr := errors.New("update failed")
				repo := &fakeOrderRepository{found: o, updateErr: wantErr}
				err := op.run(NewUpdateOrderUseCase(repo), context.Background(), o.ID().String())
				if !errors.Is(err, wantErr) || repo.findCalls != 1 || repo.updateCalls != 1 {
					t.Errorf("repository=%+v, error=%v", repo, err)
				}
			})
		})
	}
}
