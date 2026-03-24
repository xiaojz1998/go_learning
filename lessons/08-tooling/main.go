package main

import (
	"fmt"
	"strings"
	"sync"
)

type Counter struct {
	mu    sync.Mutex
	value int
}

func (c *Counter) Add(delta int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value += delta
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

func normalizeTags(tags []string) []string {
	normalized := make([]string, 0, len(tags))
	for _, tag := range tags {
		trimmed := strings.TrimSpace(strings.ToLower(tag))
		if trimmed != "" {
			normalized = append(normalized, trimmed)
		}
	}
	return normalized
}

func main() {
	counter := &Counter{}
	counter.Add(3)
	counter.Add(2)

	fmt.Println("counter:", counter.Value())
	fmt.Println("tags:", normalizeTags([]string{" Go ", "TEST", "", " Api "}))
}
