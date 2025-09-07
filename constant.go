package main

import "fmt"

func main() {
	const firstName string = "John"
	const lastName = "Doe"

	// firstName = "Jane" // gabisa diubah lagi (reassign)
	// lastName = "Doe" // gabisa diubah lagi (reassign)

	fmt.Println(firstName, lastName)

	// Multiple constant
	const (
		firstName2 string = "Jane"
		lastName2 = "Doe"
	)

	fmt.Println(firstName2, lastName2)
}