package main

import (
	"errors"
	"fmt"
)

// basic function
func add(a int, b int) int {
	return a + b
}

// same type params can be grouped
func multiply(a, b int) int {
	return a * b
}

// multiple return values
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// named return values
func rectangle(width, height float64) (area, perimeter float64) {
	area = width * height
	perimeter = 2 * (width + height)
	return // naked return, uses named values
}

// variadic function
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// functions are first class
func apply(fn func(int) int, value int) int {
	return fn(value)
}

func main() {
	fmt.Println("add:", add(2, 3))
	fmt.Println("multiply:", multiply(4, 5))

	// multiple returns
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("divide:", result)
	}

	// named returns
	a, p := rectangle(5, 3)
	fmt.Println("area:", a, "perimeter:", p)

	// variadic
	fmt.Println("sum:", sum(1, 2, 3, 4, 5))

	// passing slice to variadic with ...
	nums := []int{10, 20, 30}
	fmt.Println("sum slice:", sum(nums...))

	// anonymous function
	double := func(x int) int {
		return x * 2
	}
	fmt.Println("double:", double(5))

	// passing function
	fmt.Println("apply:", apply(double, 10))

	// closure - captures outer variable
	counter := func() func() int {
		count := 0
		return func() int {
			count++
			return count
		}
	}()
	fmt.Println(counter(), counter(), counter()) // 1 2 3
}
