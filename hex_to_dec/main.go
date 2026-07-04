package main

import (
	"fmt"
	m "math/big"
	"strings"
)

func main() {
	fmt.Println("Enter hex number or 'stop' to exit:")

	var input string
	for {
		input = strings.ToLower(input)

		// In Go, the & symbol is the address operator. When placed in front of a variable, it returns the exact memory address where that variable's value is stored in the computer's RAM.

		fmt.Scanln(&input)

		if input == "stop" {
			break
		}

		i := new(m.Int)

		if _, ok := i.SetString(processHex(input), 16); !ok {
			fmt.Println("failed!")
			continue
		}
		fmt.Println(i)
	}
}

func processHex(hexStr string) string {
	return strings.TrimPrefix(hexStr, "0x")
}
