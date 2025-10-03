package main

import "fmt"

func main() {
	// Numeric
	const pi float64 = 3.1415926
	var (
		var1 int = 1
		var2     = 2
	)
	var3, var4 := 3, 4

	// Boolean
	var varFalse bool = false

	// String
	var varString = "text"

	// Derived (array, pointer, map, interface, struct)
	//  The pair of setting values makes the varArray "used" without printing
	var varArray [2]int
	varArray[0] = 1
	varArray[1] = 2
	//varArray[2]  out of bounds

	// Alternate method of making array, whilst declaring values - and doesn't need length specifying
	varArray2 := []int{1, 2}
	fmt.Println(varArray2[0:], varArray2[0], varArray2[1])

	fmt.Println(var1, var2, var3, var4, varFalse, varString)
}
