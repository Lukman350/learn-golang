package main

import (
	"fmt"
	"reflect"
)

type Sample struct {
	Name string `required:"true" max:"10"`
}

type Person struct {
	Name string `required:"true" max:"10"`
	Address string `required:"true" max:"10"`
	Email string `required:"true" max:"10"`
}

func readField(value any) {
	valueType := reflect.TypeOf(value)

	fmt.Println("Type Name:", valueType.Name())
	for i := 0; i < valueType.NumField(); i++ {
		valueField := valueType.Field(i)
		fmt.Println("==========", valueField.Name, "==========")
		fmt.Println("Type:", valueField.Type)
		fmt.Println("required: ", valueField.Tag.Get("required"))
		fmt.Println("max chars: ", valueField.Tag.Get("max"))
	}
}

func IsValid(value any) (result bool) {
	result = true

	t := reflect.TypeOf(value)

	for i := 0; i < t.NumField(); i++ {
		f :=  t.Field(i)

		if f.Tag.Get("required") == "true" {
			data := reflect.ValueOf(value).Field(i).Interface()
			result = data != ""
			if result == false {
				return result
			}
		}
	}

	return result
}

func main() {
	readField(Sample{
		Name: "John Doe",
	})
	person := Person{
		Name: "Jane Doe",
		Address: "asd",
		Email: "asd",
	}
	readField(person)

	fmt.Println(IsValid(person))
}