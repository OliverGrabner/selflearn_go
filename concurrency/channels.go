package main

import "fmt"

func main() {
	// create channel
	ch := make(chan int)

	// send and receive are blocking
	go func() {
		ch <- 42 // send
	}()

	value := <-ch // receive, blocks until value available
	fmt.Println("received:", value)

	// channel direction in function signatures
	// chan<- int = send only
	// <-chan int = receive only

	// example: producer consumer
	producer := func(ch chan<- int) {
		for i := 0; i < 5; i++ {
			ch <- i
		}
		close(ch) // important: close when done sending
	}

	consumer := func(ch <-chan int) {
		for v := range ch { // range until closed
			fmt.Println("consumed:", v)
		}
	}

	ch2 := make(chan int)
	go producer(ch2)
	consumer(ch2)

	// check if channel is closed
	ch3 := make(chan int)
	go func() {
		ch3 <- 1
		close(ch3)
	}()

	v, ok := <-ch3
	fmt.Println("value:", v, "open:", ok)
	v, ok = <-ch3
	fmt.Println("value:", v, "open:", ok) // 0, false

	// sending to closed channel panics!
	// close(ch3)
	// ch3 <- 1 // panic

	// nil channel blocks forever
	// var nilCh chan int
	// nilCh <- 1 // blocks forever
	// <-nilCh    // blocks forever

	// passing data between goroutines
	results := make(chan int)

	go func() {
		sum := 0
		for i := 1; i <= 10; i++ {
			sum += i
		}
		results <- sum
	}()

	fmt.Println("sum:", <-results)
}
