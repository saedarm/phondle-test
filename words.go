package main

import (
	"bufio"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
)

var wordLists = make(map[string][]string)

func init() {
	difficulties := []string{"easy", "medium", "hard", "obscure"}
	for _, diff := range difficulties {
		path := filepath.Join("words", diff+".txt")
		file, err := os.Open(path)
		if err != nil {
			log.Printf("Warning: Could not load %s word list: %v", diff, err)
			continue
		}
		defer file.Close()

		var words []string
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			word := strings.TrimSpace(scanner.Text())
			if word != "" {
				words = append(words, word)
			}
		}

		if err := scanner.Err(); err != nil {
			log.Printf("Warning: Error reading %s word list: %v", diff, err)
			continue
		}

		wordLists[diff] = words
	}
}

func getWord(difficulty string) string {
	words := wordLists[difficulty]
	if len(words) == 0 {
		log.Printf("No words found for difficulty %s, falling back to medium", difficulty)
		words = wordLists["medium"]
		if len(words) == 0 {
			return "fallback"
		}
	}
	return words[rand.Intn(len(words))]
}
