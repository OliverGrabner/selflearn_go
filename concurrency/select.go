package main

import (
	"fmt"
	"time"
)

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "from ch1"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "from ch2"
	}()

	// select waits on multiple channels
	// picks whichever is ready first
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println(msg1)
		case msg2 := <-ch2:
			fmt.Println(msg2)
		}
	}

	// default case - non-blocking
	ch3 := make(chan int)
	select {
	case v := <-ch3:
		fmt.Println("received:", v)
	default:
		fmt.Println("no value ready")
	}

	// timeout pattern
	ch4 := make(chan int)
	go func() {
		time.Sleep(2 * time.Second)
		ch4 <- 1
	}()

	select {
	case v := <-ch4:
		fmt.Println("got:", v)
	case <-time.After(500 * time.Millisecond):
		fmt.Println("timeout!")
	}

	// done channel pattern
	done := make(chan struct{})
	data := make(chan int)

	go func() {
		for {
			select {
			case <-done:
				fmt.Println("stopping")
				return
			case v := <-data:
				fmt.Println("processing:", v)
			}
		}
	}()

	data <- 1
	data <- 2
	close(done) // signal to stop
	time.Sleep(100 * time.Millisecond)

	// random selection when multiple ready
	ch5 := make(chan int, 1)
	ch6 := make(chan int, 1)
	ch5 <- 1
	ch6 <- 2

	select {
	case <-ch5:
		fmt.Println("ch5")
	case <-ch6:
		fmt.Println("ch6")
	}
	// picks randomly if both ready
}
