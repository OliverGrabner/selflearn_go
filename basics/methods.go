package main

import (
	"fmt"
	"math"
)

type Rectangle struct {
	Width, Height float64
}

// method with value receiver - gets a copy
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// method with pointer receiver - can modify
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

// convention: if one method needs pointer, use pointer for all
func (r *Rectangle) Double() {
	r.Scale(2)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// methods on any type (must be in same package)
type MyInt int

func (m MyInt) IsPositive() bool {
	return m > 0
}

func main() {
	rect := Rectangle{Width: 10, Height: 5}
	fmt.Println("area:", rect.Area())
	fmt.Println("perimeter:", rect.Perimeter())

	// pointer receiver method
	rect.Scale(2) // go auto converts rect to &rect
	fmt.Println("scaled:", rect)

	// calling on pointer works too
	rectPtr := &Rectangle{Width: 3, Height: 4}
	fmt.Println("ptr area:", rectPtr.Area()) // auto deref

	// custom type method
	var num MyInt = 42
	fmt.Println("is positive:", num.IsPositive())

	// method values - bind method to variable
	areaFunc := rect.Area
	fmt.Println("method value:", areaFunc())

	// method expressions - need to pass receiver
	areaExpr := Rectangle.Area
	fmt.Println("method expr:", areaExpr(rect))
}
