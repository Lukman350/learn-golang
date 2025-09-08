package main

import (
	"errors"
	"fmt"
)

var (
	ValidationError = errors.New("validation error")
	NotFoundError = errors.New("not found error")
)

func getById(id string) error {
	if id == "" {
		return ValidationError
	}

	if id != "John" {
		return NotFoundError
	}

	return nil
}

func main() {
	err := getById("")
	if err != nil {
		if errors.Is(err, ValidationError) || errors.Is(err, NotFoundError) {
			fmt.Println(err.Error())
		} else {
			fmt.Println("Internal Server Error")
		}
	}
}