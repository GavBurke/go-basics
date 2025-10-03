package main

import "fmt"

func main() {
	x := []int{1, 2, 3, 4, 5}

	for _, i := range x { // The _ means we don't use the index value inside the loop
		fmt.Println(i)
	}
}
