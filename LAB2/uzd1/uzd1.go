// Patriks Gustavs Rinkevičs 241RDB044
package main

import (
	"fmt"
	"unicode"
)

func main() {
	var word1 = map[rune]int{}
	var iword1 string
	var iword2 string
	fmt.Print("First word: ")
	fmt.Scan(&iword1)
	fmt.Print("Second word: ")
	fmt.Scan(&iword2)

	for _, char := range iword1 {
		word1[unicode.ToLower(char)]++
	}
	for _, char := range iword2 {
		char = unicode.ToLower(char)
		val, exists := word1[char]
		if !exists {
			fmt.Println("NO")
			return
		}
		if val > 1 {
			word1[char]--
			continue
		}
		delete(word1, char)

	}
	if len(word1) != 0 {
		fmt.Println("NO")
		return
	}
	fmt.Println("YES")
}
