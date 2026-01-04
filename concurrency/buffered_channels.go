package main

import "fmt"

func main() {
	// unbuffered - blocks until receiver ready
	unbuffered := make(chan int)
	go func() {
		unbuffered <- 1 // blocks until received
	}()
	fmt.Println(<-unbuffered)

	// buffered - can hold n values without blocking
	buffered := make(chan int, 3)
	buffered <- 1 // doesn't block
	buffered <- 2 // doesn't block
	buffered <- 3 // doesn't block
	// buffered <- 4 // would block - buffer full

	fmt.Println("buffered len:", len(buffered), "cap:", cap(buffered))

	fmt.Println(<-buffered) // 1
	fmt.Println(<-buffered) // 2
	fmt.Println(<-buffered) // 3

	// use case: rate limiting, batching
	jobs := make(chan int, 5)
	for i := 0; i < 5; i++ {
		jobs <- i
	}
	close(jobs)

	for job := range jobs {
		fmt.Println("processing job:", job)
	}

	// semaphore pattern - limit concurrent operations
	sem := make(chan struct{}, 3) // max 3 concurrent

	for i := 0; i < 10; i++ {
		sem <- struct{}{} // acquire
		go func(id int) {
			defer func() { <-sem }() // release
			fmt.Println("worker", id, "running")
		}(i)
	}

	// wait for all to finish (crude way)
	for i := 0; i < cap(sem); i++ {
		sem <- struct{}{}
	}
	fmt.Println("all done")
}
