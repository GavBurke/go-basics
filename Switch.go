package main

import "fmt"

func main() {
	x := 1

	switch x {
	case 1:
		fmt.Println(x)
	case 2: // do nothing
	default:
		fmt.Printf("%d", x)
	}

}
