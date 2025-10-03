package main

import "fmt"

func main() {
	var x int // Could better change for to be "for x := 1" so dont need var
	for x = 1; x <= 5; x++ {
		fmt.Println(x)
		if x == 5 {
			fmt.Println()
		}
	}

	// Typical "while" loop way
	x = 1
	for x <= 5 {
		fmt.Println(x)
		x++ // Forgetting this will run forever!
	}

}
