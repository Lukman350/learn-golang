package main

import "fmt"

type Customer struct {
	Name    string
	Address string
	Age     int
}

// Struct Method
func (customer Customer) sayHello() {
	fmt.Println("Hello, my name is", customer.Name)
	fmt.Println("I'm from", customer.Address)
	fmt.Printf("I'm %d years old\n", customer.Age)
}

func main() {
	var john Customer
	john.Name = "John Doe"
	john.Address = "California, USA"
	john.Age = 24

	fmt.Println(john)
	fmt.Println(john.Name)
	fmt.Println(john.Address)
	fmt.Println(john.Age)

	jane := Customer{
		Name: "Jane Doe",
		Address: "Las Vegas, USA",
		Age: 28,
	}
	fmt.Println(jane)

	michael := Customer{"Michael Jordan", "Miami, USA", 32}
	fmt.Println(michael)

	// Struct method
	john.sayHello()
	jane.sayHello()
	michael.sayHello()
}