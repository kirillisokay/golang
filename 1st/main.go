package main

import "fmt"

func main() {
	fmt.Println("Hello World!")

	var x int

	// int - can be negative, uint - can't

	fmt.Println(x)
	x = 1
	fmt.Println(x)

	y, z := 4, "String"
	fmt.Println(y, z)

}
