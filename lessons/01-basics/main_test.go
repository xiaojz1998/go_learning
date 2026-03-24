package main

import "testing"

func TestStudentAverage(t *testing.T) {
	student := Student{Scores: []int{80, 90, 100}}

	if got := student.Average(); got != 90 {
		t.Fatalf("Average() = %v, want 90", got)
	}
}

func TestDescribeScore(t *testing.T) {
	student := Student{Scores: []int{100, 80}}

	if got := DescribeScore(student); got != "average score: 90.0" {
		t.Fatalf("DescribeScore() = %q", got)
	}
}
