package main

import "fmt"

func main() {
	// & gets address, * dereferences
	x := 42
	p := &x
	fmt.Println("x:", x)
	fmt.Println("address:", p)
	fmt.Println("value at address:", *p)

	// modify through pointer
	*p = 100
	fmt.Println("x after:", x)

	// zero value is nil
	var ptr *int
	fmt.Println("nil pointer:", ptr)
	// *ptr = 10 // panic! nil dereference

	// new() allocates and returns pointer
	num := new(int)
	*num = 42
	fmt.Println("new:", *num)

	// pass by value - copy
	a := 10
	increment(a)
	fmt.Println("after increment:", a) // still 10

	// pass pointer to modify
	incrementPtr(&a)
	fmt.Println("after incrementPtr:", a) // 11

	// slices, maps, channels are reference types
	// they contain pointers internally
	slice := []int{1, 2, 3}
	modifySlice(slice)
	fmt.Println("slice after:", slice) // modified

	// no pointer arithmetic in go (unlike C)
	// can't do p++ or p + 1

	// pointers to structs
	type Person struct {
		Name string
		Age  int
	}

	person := &Person{Name: "alice", Age: 30}
	fmt.Println("name:", person.Name) // auto deref, same as (*person).Name
	person.Age = 31                   // can modify directly

	// pointer receivers in methods - already covered in methods.go
}

func increment(n int) {
	n++ // modifies copy only
}

func incrementPtr(n *int) {
	*n++ // modifies original
}

func modifySlice(s []int) {
	s[0] = 999 // modifies original - slice header is copied but points to same array
}
