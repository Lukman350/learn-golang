package main

import (
	"belajar-golang-dasar/database"
	"belajar-golang-dasar/helper"
	_ "belajar-golang-dasar/internal"
	"fmt"
)

func main() {
	result := helper.SayHello("John Doe")
	fmt.Println(result)

	person := helper.Person{Name: "John Doe", Age: 30, Address: "Los Angeles, USA"}
	fmt.Println(person)

	fmt.Println(helper.Application)
	// fmt.Println(helper.getApplicationName) // error private modifier
	fmt.Println(database.GetConnection())
}