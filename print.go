package main

import "fmt"

func printNum(num *int) {
	fmt.Println("num: ", num)
	fmt.Println("*num: ", *num)
	*num = 12
}
