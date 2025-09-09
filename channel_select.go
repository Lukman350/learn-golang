package main

import (
	"fmt"
	"runtime"
)

func getAverage(numbers []int, ch chan float64) {
	sum := 0

	for _, num := range numbers {
		sum += num
	}

	ch <- float64(sum) / float64(len(numbers))
}

func getMax(numbers []int, ch chan int) {
	max := numbers[0]

	for _, num := range numbers {
		if max < num {
			max = num
		}
	}

	ch <- max
}

func main() {
	runtime.GOMAXPROCS(2)

	numbers := []int{9,3,1,2,5,61,2,418,491,512,128,64,32}

	ch1 := make(chan float64)
	go getAverage(numbers, ch1)

	ch2 := make(chan int)
	go getMax(numbers, ch2)

	for i := 0; i < 2; i++ {
		select {
		case avg := <-ch1:
			fmt.Printf("Avg \t: %.2f \n", avg)
		case max := <-ch2:
			fmt.Printf("Max \t: %d \n", max)
		}
	}
}