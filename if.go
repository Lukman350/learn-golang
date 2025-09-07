package main

import "fmt"

func main() {
	name := "Michael"

	if name == "John" {
		fmt.Println("Hello John")
	} else if name == "Jane" {
		fmt.Println("Hello Jane")
	} else {
		fmt.Println("Hi, what's your name?")
	}

	// short statement
	if length := len(name); length > 5 {
		fmt.Println("Your name is too long")
	} else {
		fmt.Println("Your name are correct")
	}
}