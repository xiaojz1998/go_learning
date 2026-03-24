package main

import (
	"fmt"

	"github.com/xiaojz1998/go_learning/lessons/02-packages/calculator"
	"github.com/xiaojz1998/go_learning/lessons/02-packages/greeter"
	"github.com/xiaojz1998/go_learning/shared/kit/banner"
)

func main() {
	fmt.Println(banner.LessonHeader("02 Packages"))
	fmt.Println(greeter.Hello("Gopher"))
	fmt.Println("2 + 3 + 4 =", calculator.Sum(2, 3, 4))
	fmt.Println("6 * 7 =", calculator.Multiply(6, 7))
}
