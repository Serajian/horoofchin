package main

import (
	"fmt"
	"horoofchin/horoofchin"
	"horoofchin/logger"
	"strings"
)

func main() {
	//fmt.Println("welcome to horoofchin")
	logger.Blue("welcome to horoofchin")

	logger.Yellow("Enter a sample word: ")

	var input string
	_, err := fmt.Scan(&input)
	if err != nil {
		logger.Red(err)
		return
	}
	logger.Blue("your chars: ")
	chars := split(input)
	for char := range chars {
		logger.Green(chars[char])
	}

	patterns := horoofchin.Permutations(len(chars))
	var totalWords []string
	for _, pattern := range patterns {
		var tempWord []string
		for _, p := range pattern {
			tempWord = append(tempWord, chars[p])
		}
		totalWords = append(totalWords, strings.Join(tempWord, ""))
	}

	logger.Red("----")
	logger.Blue("total words: ")
	logger.Blue(len(totalWords))
	logger.Red("----")

	counter := 0
	pageSize := 5
	for {
		if counter >= len(totalWords) {
			break
		}
		if pageSize >= len(totalWords) {
			pageSize = len(totalWords)
		}
		for i := counter; i < pageSize; i++ {
			if totalWords[i] == "" {
				break
			}
			logger.Green(totalWords[i])
			counter++
		}
		if counter >= len(totalWords) {
			logger.Blue("FINISHED")
			break
		}
		pageSize += 3
		logger.Red("----")
		logger.Blue("remaining words: ")
		logger.Blue(len(totalWords) - counter)
		logger.Red("----")
		logger.Yellow("press [n] to next | press any key to reset")
		var key string
		_, _ = fmt.Scan(&key)
		if key != "n" {
			break
		}
	}
}

func split(input string) []string {
	return strings.Split(input, "")
}
