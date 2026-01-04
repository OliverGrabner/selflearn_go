package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup

	// launch 5 goroutines
	for i := 0; i < 5; i++ {
		wg.Add(1) // increment counter before goroutine
		go func(id int) {
			defer wg.Done() // decrement when done
			fmt.Println("worker", id, "starting")
			time.Sleep(100 * time.Millisecond)
			fmt.Println("worker", id, "done")
		}(i)
	}

	wg.Wait() // blocks until counter is 0
	fmt.Println("all workers finished")

	// common mistake: adding inside goroutine
	// wg.Add(1) must be called BEFORE go func()

	// practical example: parallel fetch
	urls := []string{"url1", "url2", "url3"}
	results := make([]string, len(urls))

	var wg2 sync.WaitGroup
	for i, url := range urls {
		wg2.Add(1)
		go func(idx int, u string) {
			defer wg2.Done()
			results[idx] = "fetched: " + u // each writes to own index, safe
		}(i, url)
	}

	wg2.Wait()
	fmt.Println("results:", results)

	// combining with channels
	jobs := make(chan int, 10)
	var wg3 sync.WaitGroup

	// worker pool
	for w := 0; w < 3; w++ {
		wg3.Add(1)
		go func(id int) {
			defer wg3.Done()
			for job := range jobs {
				fmt.Printf("worker %d processing job %d\n", id, job)
			}
		}(w)
	}

	// send jobs
	for j := 0; j < 9; j++ {
		jobs <- j
	}
	close(jobs) // close so workers exit range loop

	wg3.Wait()
	fmt.Println("all jobs done")
}
