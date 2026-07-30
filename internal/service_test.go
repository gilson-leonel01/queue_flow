package queueflow

import "testing"

func TestEstimateWaitMinutes(t *testing.T) {
	tests := []struct {
		name    string
		ahead   int
		average float64
		want    int
	}{
		{name: "empty queue", ahead: 0, average: 8, want: 0},
		{name: "rounds upward", ahead: 3, average: 2.5, want: 8},
		{name: "invalid average", ahead: 3, average: 0, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EstimateWaitMinutes(tt.ahead, tt.average); got != tt.want {
				t.Fatalf("EstimateWaitMinutes() = %d, want %d", got, tt.want)
			}
		})
	}
}
