package main

import "fmt"

func main() {
	var a = 10
	var b = 10
	var c = a + b

	fmt.Println(c)

	c = a * b
	fmt.Println(c)
	c = a / b
	fmt.Println(c)
	c = a % b
	fmt.Println(c)

	// Augmented Assignments
	fmt.Println("===================================")
	a += 10
	fmt.Println(a)
	a -= 10
	fmt.Println(a)
	a *= 10
	fmt.Println(a)
	a /= 10
	fmt.Println(a)
	a %= 10
	fmt.Println(a)
	
	// Unary operator
	fmt.Println("===================================")
	a++
	fmt.Println(a)
	a--
	fmt.Println(a)

}