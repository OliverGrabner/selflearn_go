package main

import "fmt"

func main() {
	// if - no parentheses needed
	x := 10
	if x > 5 {
		fmt.Println("x is greater than 5")
	}

	// if with init statement
	if y := 20; y > 15 {
		fmt.Println("y is", y) // y only exists in this block
	}

	// if-else
	score := 75
	if score >= 90 {
		fmt.Println("A")
	} else if score >= 80 {
		fmt.Println("B")
	} else {
		fmt.Println("C or below")
	}

	// switch - no break needed, implicit
	day := "monday"
	switch day {
	case "monday":
		fmt.Println("start of week")
	case "friday":
		fmt.Println("almost weekend")
	case "saturday", "sunday": // multiple values
		fmt.Println("weekend")
	default:
		fmt.Println("midweek")
	}

	// switch with no condition (like if-else chain)
	num := 15
	switch {
	case num < 0:
		fmt.Println("negative")
	case num == 0:
		fmt.Println("zero")
	case num > 0:
		fmt.Println("positive")
	}

	// for - the only loop in go, no while
	for i := 0; i < 3; i++ {
		fmt.Println("loop:", i)
	}

	// for as while
	count := 0
	for count < 3 {
		fmt.Println("while-style:", count)
		count++
	}

	// infinite loop
	// for {
	//     break // need this or it runs forever
	// }

	// range over slice
	nums := []int{10, 20, 30}
	for i, v := range nums {
		fmt.Println("index:", i, "value:", v)
	}

	// range - ignore index with _
	for _, v := range nums {
		fmt.Println("value only:", v)
	}

	// range over map
	m := map[string]int{"a": 1, "b": 2}
	for k, v := range m {
		fmt.Println("key:", k, "value:", v)
	}

	// break and continue work as expected
	for i := 0; i < 10; i++ {
		if i == 3 {
			continue
		}
		if i == 7 {
			break
		}
		fmt.Println("bc loop:", i)
	}

	// defer - runs when function exits, LIFO order
	defer fmt.Println("first defer")
	defer fmt.Println("second defer")
	fmt.Println("main code")
	// output: main code, second defer, first defer
}
