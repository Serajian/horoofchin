package main

import (
	"fmt"
	"horoofchin/horoofchin"
	"strings"
)

func main() {
	fmt.Println("welcome to horoofchin")

	fmt.Print("Enter a sample word: ")

	var input string
	_, err := fmt.Scan(&input)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("your chars: ")
	chars := split(input)
	for char := range chars {
		fmt.Println(chars[char])
	}

	patterns := horoofchin.Permutations(len(chars))
	for _, pattern := range patterns {
		var tempWord []string
		for _, p := range pattern {
			tempWord = append(tempWord, chars[p])
		}

		fmt.Println(strings.Join(tempWord, ""))
	}
}

func split(input string) []string {
	return strings.Split(input, "")
}
