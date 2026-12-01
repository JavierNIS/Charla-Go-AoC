package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// work pretends to be something slow, like a request or a heavy computation
func work(id int) int {
	time.Sleep(100 * time.Millisecond)
	return id * id
}

func main() {
	// 1. Ten slow tasks in parallel with goroutines and a channel
	start := time.Now()

	results := make(chan int)
	var wg sync.WaitGroup

	for i := 1; i <= 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			results <- work(id)
		}(i)
	}

	// Close the channel once every goroutine is done
	go func() {
		wg.Wait()
		close(results)
	}()

	sum := 0
	for r := range results {
		sum += r
	}
	fmt.Println("sum:", sum)
	fmt.Println("elapsed:", time.Since(start).Round(time.Millisecond)) // sequential would take ~1s

	// 2. Goroutines are cheap: start 100k of them
	const n = 100_000
	var counter sync.WaitGroup
	block := make(chan struct{})
	for i := 0; i < n; i++ {
		counter.Add(1)
		go func() {
			defer counter.Done()
			<-block // wait so all of them are alive at the same time
		}()
	}
	fmt.Println("goroutines alive:", runtime.NumGoroutine())
	close(block)
	counter.Wait()
}
