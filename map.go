package main

import "fmt"

func main() {
	// var person = map[string]string{}
	// person["name"] = "John Doe"
	// person["address"] = "USA"

	person := map[string]string{
		"name":    "John Doe",
		"address": "USA",
	}

	fmt.Println(person["name"])
	fmt.Println(person["address"])
	fmt.Println(person)

	fmt.Println("\n=============================================")

	book := make(map[string]string)
	book["title"] = "Learn Golang"
	book["author"] = "John Doe"
	book["year"] = "2025"

	fmt.Println(book)
	delete(book, "year")
	fmt.Println(book)
	
}