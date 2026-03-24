package main

import (
	"errors"
	"fmt"

	"github.com/xiaojz1998/go_learning/lessons/03-errors-testing/age"
)

func main() {
	value, err := age.ParseAdultAge("21")
	if err != nil {
		fmt.Println("unexpected error:", err)
		return
	}

	fmt.Println("adult age parsed:", value)

	_, err = age.ParseAdultAge("-1")
	if errors.Is(err, age.ErrNegativeAge) {
		fmt.Println("captured sentinel error:", err)
	}
}
