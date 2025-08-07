package main

import (
	"fmt"
)

func main() {
	a := 10
	var ptr *int = &a
	fmt.Println("a: ", a)
	fmt.Println("address of a: ", ptr)
	*ptr = 15
	fmt.Println("a: ", a)
	fmt.Println("address of a: ", ptr)

	printNum(ptr)

	fmt.Println("*ptr: ", *ptr)
}
