package main

import "fmt"

type scorer interface {
	Average() float64
}

type Student struct {
	Name   string
	Scores []int
}

func (s Student) Average() float64 {
	if len(s.Scores) == 0 {
		return 0
	}

	sum := 0
	for _, score := range s.Scores {
		sum += score
	}
	return float64(sum) / float64(len(s.Scores))
}

func DescribeScore(s scorer) string {
	return fmt.Sprintf("average score: %.1f", s.Average())
}

func main() {
	student := Student{
		Name:   "Alice",
		Scores: []int{90, 95, 88},
	}

	fmt.Println("student:", student.Name)
	fmt.Println(DescribeScore(student))
	fmt.Println("bonus map example:", map[string]int{"go": 1, "tests": 2})
}
