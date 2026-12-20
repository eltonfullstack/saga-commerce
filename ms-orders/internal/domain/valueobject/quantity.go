package valueobject

import "fmt"

type Quantity struct {
	value int32
}

func NewQuantity(value int32) (Quantity, error) {
	if value <= 0 {
		return Quantity{}, fmt.Errorf("quantity must be grater than zero")
	}

	return Quantity{
		value: value,
	}, nil
}

func (q Quantity) Value() int32 {
	return q.value
}
