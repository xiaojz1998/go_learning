package main

import (
	"context"
	"testing"
	"time"
)

func TestFanInSum(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if got := fanInSum(ctx, []int{1, 2, 3, 4}); got != 10 {
		t.Fatalf("fanInSum() = %d, want 10", got)
	}
}
