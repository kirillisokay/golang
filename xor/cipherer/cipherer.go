package cipherer

import (
	"encoding/base64"
	"fmt"
	"os"
)

func Cipher(rawString, secret string) string {
	return base64.StdEncoding.EncodeToString(
		process(
			[]byte(rawString),
			[]byte(secret),
		),
	)
}

func Decipher(cipheredText, secret string) string {
	cipheredBytes, err := base64.StdEncoding.DecodeString(cipheredText)
	if err != nil {
		fmt.Println("An error occured while processing the ciphered data! Exiting now...")
		os.Exit(1)
	}

	decryptedBytes := process(cipheredBytes, []byte(secret))

	if len(decryptedBytes) == 0 {
		fmt.Println("Decryption failed. Exiting now...")
		os.Exit(1)
	}

	return string(decryptedBytes)
}

func process(input, secret []byte) []byte {
	if len(secret) == 0 {
		fmt.Println("Secret key cannot be empty. Exiting now...")
		os.Exit(1)
	}
	for i, b := range input {
		input[i] = b ^ secret[i%len(secret)]
	}

	return input
}
