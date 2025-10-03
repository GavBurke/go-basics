package main

func ChangeValue(x *int) { // The type needs changing from int to *int to use *x
	*x = 2
}
