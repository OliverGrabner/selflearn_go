package main

import "fmt"

// constants must be known at compile time
const Pi = 3.14159
const AppName = "myapp"

// grouped
const (
	StatusOK    = 200
	StatusError = 500
)

// iota - auto incrementing, resets each const block
const (
	Sunday = iota // 0
	Monday        // 1
	Tuesday       // 2
	Wednesday     // 3
	Thursday      // 4
	Friday        // 5
	Saturday      // 6
)

// iota tricks
const (
	_  = iota             // skip 0
	KB = 1 << (10 * iota) // 1024
	MB                    // 1048576
	GB                    // 1073741824
)

// typed vs untyped constants
const UntypedInt = 100      // can be used as any numeric type
const TypedInt int = 100    // strictly int

func main() {
	fmt.Println("Pi:", Pi)
	fmt.Println("Days:", Sunday, Monday, Tuesday)
	fmt.Println("Sizes:", KB, MB, GB)

	// untyped constant adapts
	var f float64 = UntypedInt
	var i int = UntypedInt
	fmt.Println(f, i)
}
