package main

import "fmt"

func main() {
	names := [...]string{"John", "Doe", "Jane", "Doe"}
	slice1 := names[0:2]
	fmt.Println(slice1)
	
	slice2 := names[2:4]
	fmt.Println(slice2)

	slice3 := names[:1]
	fmt.Println(slice3)

	slice4 := names[2:3]
	fmt.Println(slice4)

	slice5 := names[:]
	fmt.Println(slice5)

	fmt.Println("\n===============================================")

	days := [...]string{"Senin","Selasa","Rabu","Kamis","Jum'at","Sabtu","Minggu"}
	daySlice1 := days[5:] // [Sabtu, Minggu]
	daySlice1[0] = "Sabtu Baru"
	daySlice1[1] = "Minggu Baru"
	fmt.Println(daySlice1) // [Sabtu Baru, Minggu Baru]
	fmt.Println(days) // [Senin Selasa Rabu Kamis Jum'at Sabtu Baru Minggu Baru]

	daySlice2 := append(daySlice1, "Libur Baru")
	daySlice2[0] = "Sabtu Lama"
	fmt.Println(daySlice2) // [Sabtu Lama Minggu Baru Libur Baru]
	fmt.Println(daySlice1)
	fmt.Println(days)

	fmt.Println("\n===============================================")
	
	newSlice := make([]string, 2, 5)
	newSlice[0] = "John"
	newSlice[1] = "Doe"
	// newSlice[2] = "Jane" // error karena maksimal 2, harus pake append kalo mau add lagi
	
	fmt.Println(newSlice)
	fmt.Println(len(newSlice))
	fmt.Println(cap(newSlice))
	
	newSlice2 := append(newSlice, "Jane")
	fmt.Println(newSlice2)
	fmt.Println(len(newSlice2))
	fmt.Println(cap(newSlice2))
	
	newSlice2[0] = "Budi"
	fmt.Println(newSlice)
	fmt.Println(newSlice2)

	fmt.Println("\n===============================================")
	
	fromSlice := days[:]
	toSlice := make([]string, len(fromSlice), cap(fromSlice))
	
	copy(toSlice, fromSlice)
	
	fmt.Println(fromSlice)
	fmt.Println(toSlice)

	fmt.Println("\n===============================================")

	iniArray := [...]int{1,2,3,4,5,6,7,8}
	iniSlice := []int{1,2,3,4,5,6,7,8}

	fmt.Println(iniArray)
	fmt.Println(iniSlice)
	
}