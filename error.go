package main

import (
	"errors"
	"fmt"
)

func Pembagian(a, b int) (int, error) {
	if b == 0 || a == 0 {
		return 0, errors.New("Don't divide by zero")
	} else {
		return a / b, nil
	}
}

func main() {
	hasil, err := Pembagian(100, 0)
	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Println(hasil)
	}
}