package main

import (
	"errors"
	"fmt"
)

// ValidationError is a custom error type that carries a field name and message.
// TODO: Define the ValidationError struct with fields:
//   Field   string
//   Message string
type ValidationError struct{}

// TODO: Implement the error interface for ValidationError.
// Error() should return a string like: "validation error on field 'Name': cannot be empty"

// TODO: Define sentinel error ErrNotFound using errors.New
var ErrNotFound = errors.New("placeholder")

// User represents a simple user record.
type User struct {
	ID   int
	Name string
	Age  int
}

var users = []User{
	{ID: 1, Name: "Alice", Age: 30},
	{ID: 2, Name: "Bob", Age: 25},
}

// findUser returns the user with the given id or ErrNotFound.
// TODO: Implement this function.
func findUser(id int) (User, error) {
	return User{}, nil
}

// validateUser checks that Name is non-empty and Age is between 0 and 120.
// Return a *ValidationError for the first field that fails validation.
// TODO: Implement this function.
func validateUser(u User) error {
	return nil
}

func main() {
	// Test findUser
	u, err := findUser(1)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Found:", u.Name)
	}

	_, err = findUser(99)
	if errors.Is(err, ErrNotFound) {
		fmt.Println("Correctly got ErrNotFound for id=99")
	}

	// Test validateUser
	bad := User{Name: "", Age: 200}
	err = validateUser(bad)
	var ve *ValidationError
	if errors.As(err, &ve) {
		fmt.Printf("Validation failed: field=%s msg=%s\n", ve.Field, ve.Message)
	}
}
