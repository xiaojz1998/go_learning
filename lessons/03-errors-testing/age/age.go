package age

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrNegativeAge = errors.New("age cannot be negative")

func ParseAdultAge(input string) (int, error) {
	value, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil {
		return 0, fmt.Errorf("parse age: %w", err)
	}
	if value < 0 {
		return 0, ErrNegativeAge
	}
	if value < 18 {
		return 0, fmt.Errorf("age %d is not adult", value)
	}
	return value, nil
}
