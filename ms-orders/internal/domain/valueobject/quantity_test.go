package valueobject

import "testing"

func TestNewQuantity(t *testing.T) {
	tests := []struct {
		name    string
		value   int32
		wantErr bool
	}{
		{name: "positive", value: 1},
		{name: "zero", value: 0, wantErr: true},
		{name: "negative", value: -1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			quantity, err := NewQuantity(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewQuantity(%d) error = %v, wantErr %t", tt.value, err, tt.wantErr)
			}
			if err == nil && quantity.Value() != tt.value {
				t.Errorf("quantity = %d, want %d", quantity.Value(), tt.value)
			}
		})
	}
}
