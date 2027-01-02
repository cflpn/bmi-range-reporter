package main

import "testing"

func TestRoundOneDecimal(t *testing.T) {
	cases := []struct {
		in   float64
		want float64
	}{
		{22.857, 22.9},
		{22.74, 22.7},
		{18.46, 18.5},
		{30.0, 30.0},
	}
	for _, tc := range cases {
		if got := Round(tc.in); got != tc.want {
			t.Fatalf("Round(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
