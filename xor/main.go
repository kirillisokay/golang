package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"xor/cipherer"
)

// var cipherMode = flag.Bool("cipher", true, "Enable cipher mode. This is the default mode.")
// var decipherMode = flag.Bool("decipher", false, "Enable decipher mode")
var mode = flag.String("mode", "cipher", "Set to 'cipher' or 'decipher'. Default is 'cipher'")
var secretKey = flag.String("secret", "", "Your secret key. Must contain at least 1 character")

func main() {
	flag.Parse()

	// if *cipherMode && *decipherMode {
	// 	fmt.Println("Please specify only one mode at a time")
	// 	os.Exit(1)
	// }

	switch *mode {
	case "cipher":
		pt := getUserInput("Enter you text to cipher: ")
		fmt.Println(cipherer.Cipher(pt, *secretKey))
	case "decipher":
		dc := getUserInput("Enter you ciphered data to decipher: ")
		fmt.Println(cipherer.Decipher(dc, *secretKey))
	default:
		fmt.Println("Invalid mode. Use 'cipher' or 'decipher'")
		os.Exit(1)
	}
	if *secretKey == "" {
		fmt.Println("Please specify secret word")
		os.Exit(1)
	}
}

func getUserInput(msg string) string {
	fmt.Print(msg)

	reader := bufio.NewReader(os.Stdin)
	for {
		result, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("An error occurred while reading.")
			continue
		}

		return strings.TrimRight(result, "\n")
	}
}
