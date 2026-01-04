package main

import (
	"errors"
	"fmt"
)

// error is just an interface: Error() string

// create errors
var ErrNotFound = errors.New("not found")
var ErrInvalid = errors.New("invalid input")

// function returning error
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// custom error type
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func validateAge(age int) error {
	if age < 0 {
		return ValidationError{Field: "age", Message: "cannot be negative"}
	}
	if age > 150 {
		return ValidationError{Field: "age", Message: "unrealistic value"}
	}
	return nil
}

// wrapping errors (go 1.13+)
func readConfig() error {
	err := loadFile()
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err) // %w wraps
	}
	return nil
}

func loadFile() error {
	return errors.New("file not found")
}

func main() {
	// basic error handling
	result, err := divide(10, 0)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("result:", result)
	}

	// sentinel errors
	err = findUser(999)
	if err == ErrNotFound {
		fmt.Println("user not found")
	}

	// errors.Is - checks wrapped errors too
	if errors.Is(err, ErrNotFound) {
		fmt.Println("(using errors.Is) not found")
	}

	// custom error
	if err := validateAge(-5); err != nil {
		fmt.Println("validation error:", err)

		// type assertion to get details
		var ve ValidationError
		if errors.As(err, &ve) {
			fmt.Println("field:", ve.Field)
		}
	}

	// wrapped error
	if err := readConfig(); err != nil {
		fmt.Println("config error:", err)

		// unwrap to check original
		if errors.Is(err, errors.New("file not found")) {
			// won't match - different error instances
		}
	}

	// panic and recover - for truly exceptional cases
	safeDivide := func(a, b int) (result int) {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("recovered from:", r)
				result = 0
			}
		}()
		return a / b // will panic if b is 0
	}

	fmt.Println("safe divide:", safeDivide(10, 0))

	// don't use panic for normal errors
	// panic("something went wrong") // stops execution
}

func findUser(id int) error {
	// simulate not found
	return ErrNotFound
}
