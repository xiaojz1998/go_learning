package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func fanInSum(ctx context.Context, values []int) int {
	results := make(chan int)
	var wg sync.WaitGroup

	for _, value := range values {
		wg.Add(1)
		go func(v int) {
			defer wg.Done()
			select {
			case <-ctx.Done():
				return
			case <-time.After(10 * time.Millisecond):
				results <- v
			}
		}(value)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	sum := 0
	for value := range results {
		sum += value
	}
	return sum
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	fmt.Println("sum:", fanInSum(ctx, []int{1, 2, 3, 4, 5}))
}
