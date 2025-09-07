package main

import "fmt"

type validationError struct {
	Message string
}

type notFoundError struct {
	Message string
}

func (err *validationError) Error() string {
	return err.Message
}

func (err *notFoundError) Error() string {
	return err.Message
}

func SaveData(id string, data any) error {
	if id == "" {
		return &validationError{"Invalid ID"}
	}

	if id != "john" {
		return &notFoundError{"ID not found"}
	}

	return nil
}

func main() {
	hasil := SaveData("jane", nil)
	if hasil != nil {
		switch err := hasil.(type) {
		case *validationError:
			fmt.Println("validation error", err.Error())
		case *notFoundError:
			fmt.Println("not found error", err.Error())
		default:
			fmt.Println("internal server error", err.Error())
		}
	} else {
		fmt.Println("Sukses")
	}
}