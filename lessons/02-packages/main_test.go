package main

import (
	"testing"

	"github.com/xiaojz1998/go_learning/lessons/02-packages/calculator"
	"github.com/xiaojz1998/go_learning/lessons/02-packages/greeter"
)

func TestSum(t *testing.T) {
	if got := calculator.Sum(1, 2, 3); got != 6 {
		t.Fatalf("Sum() = %d, want 6", got)
	}
}

func TestHello(t *testing.T) {
	if got := greeter.Hello("Codex"); got != "hello, Codex" {
		t.Fatalf("Hello() = %q", got)
	}
}
