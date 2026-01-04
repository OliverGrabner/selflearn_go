package main

import (
	"fmt"
	"time"
)

func sayHello(name string) {
	for i := 0; i < 3; i++ {
		fmt.Println("hello from", name)
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	// go keyword spawns goroutine - lightweight thread
	go sayHello("goroutine")

	// main continues immediately
	sayHello("main")

	// without sleep, main exits before goroutine finishes
	time.Sleep(500 * time.Millisecond)

	// anonymous goroutine
	go func() {
		fmt.Println("anonymous goroutine")
	}()

	// goroutine with params - careful with closures!
	for i := 0; i < 3; i++ {
		go func(n int) {
			fmt.Println("goroutine:", n)
		}(i) // pass i as argument, don't capture
	}

	// wrong way - closure captures variable
	// for i := 0; i < 3; i++ {
	//     go func() {
	//         fmt.Println(i) // will probably print 3, 3, 3
	//     }()
	// }

	time.Sleep(100 * time.Millisecond)

	// goroutines are cheap - can spawn thousands
	for i := 0; i < 1000; i++ {
		go func(n int) {
			_ = n * n // do something
		}(i)
	}

	fmt.Println("spawned 1000 goroutines")
	time.Sleep(100 * time.Millisecond)

	// problem: using time.Sleep is bad
	// use channels or sync.WaitGroup instead (next files)
}
