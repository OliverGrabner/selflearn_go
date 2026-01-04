package main

import (
	"fmt"
	"math"
)

// interface - set of method signatures
type Shape interface {
	Area() float64
}

// no explicit "implements" keyword - just define the methods
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// function that accepts interface
func printArea(s Shape) {
	fmt.Printf("%T area: %.2f\n", s, s.Area())
}

// multiple interfaces
type Describable interface {
	Describe() string
}

type Product struct {
	Name  string
	Price float64
}

func (p Product) Describe() string {
	return fmt.Sprintf("%s: $%.2f", p.Name, p.Price)
}

// empty interface - accepts anything (like void* or Object)
func printAnything(v interface{}) {
	fmt.Println("value:", v)
}

// same as above, newer syntax
func printAny(v any) {
	fmt.Println("any:", v)
}

func main() {
	rect := Rectangle{Width: 10, Height: 5}
	circ := Circle{Radius: 3}

	// both satisfy Shape
	printArea(rect)
	printArea(circ)

	// slice of interfaces
	shapes := []Shape{rect, circ}
	for _, s := range shapes {
		fmt.Println("shape area:", s.Area())
	}

	// type assertion - extract concrete type
	var s Shape = rect
	r, ok := s.(Rectangle) // comma ok pattern
	if ok {
		fmt.Println("it's a rectangle:", r.Width)
	}

	// type switch
	checkType := func(i interface{}) {
		switch v := i.(type) {
		case int:
			fmt.Println("int:", v)
		case string:
			fmt.Println("string:", v)
		case Rectangle:
			fmt.Println("rectangle:", v)
		default:
			fmt.Printf("unknown: %T\n", v)
		}
	}

	checkType(42)
	checkType("hello")
	checkType(rect)

	// empty interface accepts anything
	printAnything(123)
	printAnything("test")
	printAnything(rect)

	// interface values are (type, value) pairs
	var i interface{} = "hello"
	fmt.Printf("type: %T, value: %v\n", i, i)

	// nil interface vs interface holding nil
	var p *Rectangle = nil
	var shape Shape = p
	fmt.Println("shape is nil:", shape == nil) // false! has type info
}
