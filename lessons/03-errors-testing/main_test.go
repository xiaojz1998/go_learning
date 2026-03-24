package main

import (
	"errors"
	"testing"

	"github.com/xiaojz1998/go_learning/lessons/03-errors-testing/age"
)

func TestParseAdultAge(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{name: "adult", input: "20", want: 20},
		{name: "minor", input: "17", wantErr: true},
		{name: "negative", input: "-2", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := age.ParseAdultAge(tt.input)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error")
			}
			if !tt.wantErr && got != tt.want {
				t.Fatalf("ParseAdultAge() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestNegativeAgeError(t *testing.T) {
	_, err := age.ParseAdultAge("-10")
	if !errors.Is(err, age.ErrNegativeAge) {
		t.Fatalf("expected ErrNegativeAge, got %v", err)
	}
}
