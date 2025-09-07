package main

import (
	"fmt"
	"strings"
)

// Basic Function
func sayHello() {
	fmt.Println("Hello World")
}

// Function parameters
func sayHelloTo(firstName string, lastName string) {
	fmt.Println("Hello", firstName, lastName)
}

// Return value
func getHello(name string) string {
	return "Hello " + name
}

// Multiple return values
func getFullName() (string, string, string) {
	return "John", "George", "Doe"
}

// Named multiple return values
func getCompleteName() (firstName, middleName, lastName string) {
	firstName = "John"
	middleName = "George"
	lastName = "Doe"

	return firstName, middleName, lastName
}

// Variadic Function
func sumAll(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}

	return total
}

// Function value
func getGoodBye(name string) string {
	return "Good Bye " + name
}

// Function as parameter
func sayHelloWithFilter(name string, filter Filter) {
	fmt.Println("Hello ", filter(name))
}

func filterFirstNameOnly(s string) string {
	return strings.Split(s, " ")[0]
}

// Function type declarations
type Filter func(string) string

// Anonymous Function
type Blacklist func(string) bool

func registerUser(name string, blacklist Blacklist) {
	if blacklist(name) {
		fmt.Println("You're blocked", name)
	} else {
		fmt.Println("Register successfully, name:", name)
	}
}

// recursive function
func factorialLoop(value int) int {
	result := 1
	for i := value; i > 0; i-- {
		result *= i
	}
	return result
}

func factorial(value int) int {
	if (value == 1) {
		return 1
	} else {
		return factorial(value - 1) * value
	}
}

func main() {
	sayHello()
	sayHelloTo("John", "Doe")

	result := getHello("John")
	fmt.Println(result)

	firstName, _, lastName := getFullName()

	fmt.Println(firstName, lastName)

	a,b,c := getCompleteName()

	fmt.Println(a,b,c)

	total := sumAll(1,2,3,4,5,6,7,8,9,10)
	fmt.Println(total)

	numbers := []int{10,10,10,10,10,10,10}
	total = sumAll(numbers...)

	fmt.Println(total)

	goodBye := getGoodBye
	fmt.Println(goodBye("John Doe"))

	sayHelloWithFilter("John Doe", filterFirstNameOnly)


	// anonymous function
	blacklist := func (name string) bool {
		return strings.Contains(name, "anjing")
	}
	registerUser("John anjing", blacklist)
	registerUser("John Doe", func(name string) bool {
		return name == "Anjing"
	})

	fmt.Println(factorialLoop(5))
	fmt.Println(factorial(5))
}