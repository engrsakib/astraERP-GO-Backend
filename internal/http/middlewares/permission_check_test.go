package middlewares

import "testing"

func TestClaimToInt64(t *testing.T) {
	tests := []struct {
		name    string
		input   interface{}
		want    int64
		wantOK  bool
	}{
		{"float64", float64(42), 42, true},
		{"int64", int64(7), 7, true},
		{"int", 9, 9, true},
		{"string", "42", 0, false},
		{"nil", nil, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := claimToInt64(tt.input)
			if got != tt.want || ok != tt.wantOK {
				t.Fatalf("claimToInt64(%v) = (%d, %v), want (%d, %v)", tt.input, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}
