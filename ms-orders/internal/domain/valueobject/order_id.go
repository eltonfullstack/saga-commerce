package valueobject

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var ErrInvalidOrderID = errors.New("invalid order id")

type OrderID struct {
	value uuid.UUID
}

func NewOrderID() OrderID {
	return OrderID{
		value: uuid.New(),
	}
}

// Converte uma string em um UUID e valida o seu formato
func ParseOrderID(value string) (OrderID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return OrderID{}, fmt.Errorf("%w: %v", ErrInvalidOrderID, err)
	}

	return OrderID{
		value: id,
	}, nil
}

func (id OrderID) String() string {
	return id.value.String() // retorna como string
}

// Verifica se o UUID está vazio
func (id OrderID) IsZero() bool {
	return id.value == uuid.Nil
}
