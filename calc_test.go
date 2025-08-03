package main

import (
	"math"
	"testing"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		a, b float64
		op   string
		want float64
		err  bool
	}{
		{3, 4, "+", 7, false},
		{10, 2, "-", 8, false},
		{5, 6, "*", 30, false},
		{9, 3, "/", 3, false},
		{9, 0, "/", 0, true},
		{2, 3, "%", 0, true}, // 未知运算符
	}

	for _, tc := range tests {
		got, err := calculate(tc.a, tc.b, tc.op)
		if tc.err {
			if err == nil {
				t.Errorf("%f %s %f expected error, got nil", tc.a, tc.op, tc.b)
			}
			continue
		}
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%f %s %f = %f, want %f", tc.a, tc.op, tc.b, got, tc.want)
		}
	}
}
