package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	mu    sync.Mutex
	value int
}

// Inc is NOT thread-safe: value++ compiles to read -> increment -> write.
func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

func main() {
	var counter Counter
	var wg sync.WaitGroup

	const goroutines = 1000
	const incrementsPerGoroutine = 1000

	wg.Add(goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			for range incrementsPerGoroutine {
				counter.Inc()
			}
		}()
	}

	wg.Wait()

	fmt.Printf("Expected: %d\n", goroutines*incrementsPerGoroutine)
	fmt.Printf("Actual:   %d\n", counter.value)
}