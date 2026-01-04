package main

import (
	"fmt"
	"sync"
)

func main() {
	// race condition without mutex
	counter := 0
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++ // not safe! data race
		}()
	}
	wg.Wait()
	fmt.Println("unsafe counter:", counter) // probably not 1000

	// fix with mutex
	counter = 0
	var mu sync.Mutex

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println("safe counter:", counter) // exactly 1000

	// defer unlock pattern
	safeIncrement := func() {
		mu.Lock()
		defer mu.Unlock() // unlocks even if panic
		counter++
	}
	safeIncrement()

	// RWMutex - multiple readers OR one writer
	var rwmu sync.RWMutex
	data := make(map[string]int)

	// writer
	write := func(key string, val int) {
		rwmu.Lock()
		defer rwmu.Unlock()
		data[key] = val
	}

	// reader - multiple can read simultaneously
	read := func(key string) int {
		rwmu.RLock()
		defer rwmu.RUnlock()
		return data[key]
	}

	write("a", 1)
	fmt.Println("read a:", read("a"))

	// embedding mutex in struct
	type SafeCounter struct {
		mu sync.Mutex
		v  map[string]int
	}

	sc := SafeCounter{v: make(map[string]int)}

	sc.mu.Lock()
	sc.v["key"] = 42
	sc.mu.Unlock()

	// sync.Once - run exactly once
	var once sync.Once
	init := func() {
		fmt.Println("init called")
	}

	for i := 0; i < 3; i++ {
		once.Do(init) // only prints once
	}

	// atomic operations - even faster for simple cases
	// see sync/atomic package
}
