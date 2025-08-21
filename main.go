package main

import "fmt"

type Char rune
type Characters string

func countCharacter(character Char, words Characters) int {
	counter := 0
	for i := 0; i < len(words); i++ {
		if words[i] == byte(character) {
			counter++
		}
	}
	return counter
}

func main() {
	fmt.Println(countCharacter('a', "Go automatically inserts semicolons at the end of a line."))
}
