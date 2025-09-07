package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func ChangeAddressToUSA(address *Address) {
	address.Country = "USA"
}

// Pointer Method
type Man struct {
	Name string
}

func (man *Man) Married() {
	man.Name = "Mr. " + man.Name
}

func main() {
	// Pass by value
	// address1 := Address{"East Jakarta", "Jakarta", "Indonesia"}
	// address2 := address1

	// address2.City = "South Jakarta"

	// fmt.Println(address1)
	// fmt.Println(address2)

	// Pass by reference dengan Pointer
	address1 := Address{"North Jakarta", "Jakarta", "Indonesia"}
	address2 := &address1

	address2.City = "West Jakarta"
	fmt.Println(address1)
	fmt.Println(address2)

	// Pointer function
	ChangeAddressToUSA(&address1)
	fmt.Println(address1)
	fmt.Println(address2)

	// Pointer Method
	john := Man{"John Doe"}
	john.Married()
	fmt.Println(john)
}