package main

import (
	"fmt"
	"slices"
)

func main() {
	names := []string{"John", "Jane", "Paul", "George"}
	values := []int{100, 95, 80, 75}

	fmt.Println(slices.Min(values))
	fmt.Println(slices.Max(values))
	fmt.Println(slices.Min(names))
	fmt.Println(slices.Max(names))
	fmt.Println(slices.Contains(names, "Foo"))
	fmt.Println(slices.Contains(names, "Paul"))
}