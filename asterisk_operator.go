package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {
	address1 := Address{"North Jakarta", "Jakarta", "Indonesia"}
	address2 := &address1

	address2.City = "West Jakarta"
	fmt.Println(address1)
	fmt.Println(address2)
	
	// address2 = &Address{"East Jakarta", "Jakarta", "Indonesia"}
	*address2 = Address{"South Jakarta", "Jakarta", "Indonesia"}
	fmt.Println(address1)
	fmt.Println(address2)
}