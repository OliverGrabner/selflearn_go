package main

import "fmt"

// basic struct
type Person struct {
	Name string
	Age  int
}

// nested struct
type Address struct {
	Street string
	City   string
}

type Employee struct {
	Person  // embedded - fields promoted
	Address Address
	Salary  float64
}

// struct tags - used by json, db libs etc
type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"` // ignore in json
}

func main() {
	// create struct
	p1 := Person{Name: "alice", Age: 30}
	fmt.Println("p1:", p1)

	// positional (not recommended, breaks if fields change)
	p2 := Person{"bob", 25}
	fmt.Println("p2:", p2)

	// zero value struct
	var p3 Person
	fmt.Println("zero:", p3) // {"" 0}

	// access fields
	fmt.Println("name:", p1.Name, "age:", p1.Age)

	// modify
	p1.Age = 31
	fmt.Println("modified:", p1)

	// pointer to struct
	p4 := &Person{Name: "charlie", Age: 35}
	fmt.Println("pointer:", p4.Name) // auto deref, no need for (*p4).Name

	// anonymous struct - for one-off use
	point := struct {
		X, Y int
	}{10, 20}
	fmt.Println("anon struct:", point)

	// embedded struct
	emp := Employee{
		Person:  Person{Name: "dave", Age: 40},
		Address: Address{Street: "123 Main", City: "NYC"},
		Salary:  50000,
	}
	fmt.Println("employee:", emp)
	fmt.Println("embedded name:", emp.Name)       // promoted from Person
	fmt.Println("nested city:", emp.Address.City) // not promoted

	// struct comparison - only if all fields are comparable
	a := Person{Name: "x", Age: 1}
	b := Person{Name: "x", Age: 1}
	fmt.Println("equal:", a == b) // true
}
