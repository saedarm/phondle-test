package main

import "strings"

func WordComplexity(word string) int {
	score := 0
	length := len(word)

	// Length scoring
	if length >= 8 && length <= 10 {
		score += 10
	} else if length <= 12 {
		score += 30
	} else if length <= 16 {
		score += 50
	} else {
		score += 70
	}

	// Silent letters / uncommon combos
	patterns := []string{"ght", "kn", "wr", "mb", "ps", "ph", "ae", "oe"}
	for _, p := range patterns {
		if strings.Contains(word, p) {
			score += 5
		}
	}

	// Cap complexity at 100
	if score > 100 {
		score = 100
	}
	return score
}
