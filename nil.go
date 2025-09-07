package main

import "fmt"

// nil hanya bisa digunakan di tipe data interface, function, map, slice, pointer dan channel
func NewMap(name string) map[string]string {
	if name == "" {
		return nil
	} else {
		return map[string]string{
			"name": name,
		}
	}
}

func main() {
	data := NewMap("GO")

	if data == nil {
		fmt.Println("Data Map masih kosong")
	} else {
		fmt.Println(data["name"])
	}

}