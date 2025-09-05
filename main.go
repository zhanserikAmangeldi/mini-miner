package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strconv"
)

func main() {
	counter := 0
	lead_zeros, err := getArgInt()
	if err != nil {
		fmt.Println("failed try get lead zeros:", err)
		os.Exit(1)
	}

	word := ""

	for {
		word = "students+" + strconv.Itoa(counter)
		hashed_word := sha256.Sum256([]byte(word))

		hex_word := fmt.Sprintf("%x", hashed_word[:lead_zeros/2])
		zero_or_not, err := strconv.Atoi(hex_word)
		if err != nil {
			zero_or_not = 1
			fmt.Println("failed try get lead zeros:", err)
		}

		if zero_or_not == 0 && hashed_word[lead_zeros] != 0 {
			fmt.Println(word)
			return
		}

		counter++
	}
}

func getArgInt() (int, error) {
	stringNumber := os.Args[1]
	if stringNumber == "" {
		return 2, nil
	}

	intNumber, err := strconv.Atoi(stringNumber)

	if err != nil {
		return 0, err
	}

	return intNumber, nil
}
