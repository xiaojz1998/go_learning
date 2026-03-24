package calculator

func Sum(values ...int) int {
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}

func Multiply(left, right int) int {
	return left * right
}
