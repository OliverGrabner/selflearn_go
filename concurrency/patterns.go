package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// worker pool pattern
	fmt.Println("=== Worker Pool ===")
	workerPool()

	// fan-out fan-in
	fmt.Println("\n=== Fan-Out Fan-In ===")
	fanOutFanIn()

	// pipeline
	fmt.Println("\n=== Pipeline ===")
	pipeline()

	// done channel for cancellation
	fmt.Println("\n=== Done Channel ===")
	doneChannel()
}

func workerPool() {
	jobs := make(chan int, 100)
	results := make(chan int, 100)

	// start 3 workers
	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}

	// send 9 jobs
	for j := 1; j <= 9; j++ {
		jobs <- j
	}
	close(jobs)

	// collect results
	for a := 1; a <= 9; a++ {
		fmt.Println("result:", <-results)
	}
}

func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Printf("worker %d processing job %d\n", id, j)
		time.Sleep(50 * time.Millisecond)
		results <- j * 2
	}
}

func fanOutFanIn() {
	input := make(chan int)

	// fan-out: multiple goroutines reading from same channel
	var wg sync.WaitGroup
	outputs := make([]chan int, 3)

	for i := 0; i < 3; i++ {
		outputs[i] = make(chan int)
		wg.Add(1)
		go func(out chan int) {
			defer wg.Done()
			for n := range input {
				out <- n * n
			}
			close(out)
		}(outputs[i])
	}

	// send input
	go func() {
		for i := 1; i <= 9; i++ {
			input <- i
		}
		close(input)
	}()

	// fan-in: merge multiple channels into one
	merged := merge(outputs...)

	go func() {
		wg.Wait()
	}()

	for v := range merged {
		fmt.Println("merged:", v)
	}
}

func merge(channels ...chan int) chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	for _, ch := range channels {
		wg.Add(1)
		go func(c chan int) {
			defer wg.Done()
			for v := range c {
				out <- v
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func pipeline() {
	// stage 1: generate
	gen := func(nums ...int) <-chan int {
		out := make(chan int)
		go func() {
			for _, n := range nums {
				out <- n
			}
			close(out)
		}()
		return out
	}

	// stage 2: square
	sq := func(in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			for n := range in {
				out <- n * n
			}
			close(out)
		}()
		return out
	}

	// connect pipeline
	nums := gen(2, 3, 4)
	squared := sq(nums)
	doubled := sq(squared) // chain stages

	for v := range doubled {
		fmt.Println("pipeline:", v) // 16, 81, 256
	}
}

func doneChannel() {
	done := make(chan struct{})

	// worker that respects cancellation
	go func() {
		for {
			select {
			case <-done:
				fmt.Println("cancelled, cleaning up")
				return
			default:
				fmt.Println("working...")
				time.Sleep(100 * time.Millisecond)
			}
		}
	}()

	time.Sleep(350 * time.Millisecond)
	close(done) // signal cancellation
	time.Sleep(50 * time.Millisecond)

	// in real code, use context.Context instead of done channel
	// it's the standard way to handle cancellation, deadlines, etc
}
