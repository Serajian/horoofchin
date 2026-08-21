package main

import (
	"fmt"

	"github.com/Serajian/horoofchin/horoofchin"
	"github.com/Serajian/horoofchin/logger"
)

func main() {
	logger.Blue("welcome to horoofchin")

	logger.Yellow("Enter a sample word: ")

	var input string
	_, err := fmt.Scan(&input)
	if err != nil {
		logger.Red(err)
		return
	}
	logger.Blue("your chars: ")
	for _, char := range horoofchin.Letters(input) {
		logger.Green(char)
	}

	totalWords := horoofchin.Words(input)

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
