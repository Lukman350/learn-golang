package main

import (
	"container/list"
	"fmt"
)

func main() {
	var data *list.List = list.New()
	data.PushBack("John Doe")
	data.PushBack("Jane Doe")
	data.PushBack("Michael Jordan")

	var head *list.Element = data.Front()

	fmt.Println("first", head.Value)
	fmt.Println("second", head.Next().Value)
	fmt.Println("third", head.Next().Next().Value)
	// fmt.Println("invalid", head.Next().Next().Next().Value)

	for e := data.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
}