package main

import "fmt"

func main() {

	x := 1

	fmt.Println(x)
	ChangeValue(&x) // & used to get memory location
	fmt.Println(x)
}
