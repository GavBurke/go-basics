package main

import (
	"fmt"
	"os"
)

func main() {
	osfile, oserror := os.ReadFile("For.go")
	if oserror != nil {
		fmt.Println(oserror)
	}
	fmt.Println(string(osfile))
}
