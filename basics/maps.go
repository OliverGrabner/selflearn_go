package main

import "fmt"

func main() {
	// declare and initialize
	m := map[string]int{
		"alice": 25,
		"bob":   30,
	}
	fmt.Println("map:", m)

	// make
	scores := make(map[string]int)
	scores["math"] = 95
	scores["english"] = 88
	fmt.Println("scores:", scores)

	// access
	fmt.Println("alice:", m["alice"])

	// key doesn't exist returns zero value
	fmt.Println("unknown:", m["unknown"]) // 0

	// comma ok idiom - check if key exists
	val, ok := m["charlie"]
	if ok {
		fmt.Println("charlie:", val)
	} else {
		fmt.Println("charlie not found")
	}

	// common pattern
	if age, exists := m["alice"]; exists {
		fmt.Println("alice exists, age:", age)
	}

	// delete
	delete(m, "bob")
	fmt.Println("after delete:", m)

	// iterate - order is random!
	for key, value := range m {
		fmt.Println(key, ":", value)
	}

	// map of slices
	groups := map[string][]string{
		"fruits":     {"apple", "banana"},
		"vegetables": {"carrot", "broccoli"},
	}
	fmt.Println("groups:", groups)

	// nil map - can read but not write
	var nilMap map[string]int
	fmt.Println("nil map read:", nilMap["key"]) // 0, ok
	// nilMap["key"] = 1 // panic!

	// len works on maps
	fmt.Println("map length:", len(scores))
}
