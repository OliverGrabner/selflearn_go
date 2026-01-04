package main

import "fmt"

func main() {
	// explicit declaration
	var name string = "oliver"
	var age int = 25

	// type inference
	var city = "nyc"

	// shorthand := only works inside functions
	country := "usa"

	// zero values - go initializes everything
	var count int     // 0
	var price float64 // 0.0
	var active bool   // false
	var label string  // ""

	// multiple at once
	var x, y, z int = 1, 2, 3
	a, b := 10, "hello"

	// grouped declaration
	var (
		myInt    int     = 42
		myFloat  float64 = 3.14
		myBool   bool    = true
		myString string  = "go"
		myByte   byte    = 255 // alias for uint8
		myRune   rune    = 'A' // alias for int32, for unicode
	)

	fmt.Println(name, age, city, country)
	fmt.Println("zero values:", count, price, active, label)
	fmt.Println(x, y, z, a, b)
	fmt.Println(myInt, myFloat, myBool, myString, myByte, myRune)
}
