// Patriks Gustavs Rinkevičs 241RDB044
package main

import (
	"fmt"
	"slices"
)

var sinonimi = map[string][]string{}

func add(str1 string, str2 string) {
	sinonimi[str1] = append(sinonimi[str1], str2)
	sinonimi[str2] = append(sinonimi[str2], str1)
}

func count(str string) int {
	return len(sinonimi[str])
}

func check(str1 string, str2 string) bool {
	if slices.Contains(sinonimi[str1], str2) {
		return true
	}
	return false
}

func main() {
	var input, word1, word2 string
	for {
		fmt.Print("> ")
		fmt.Scan(&input)

		switch input {
		case "add":
			fmt.Scan(&word1)
			fmt.Scan(&word2)
			add(word1, word2)
		case "check":
			fmt.Scan(&word1)
			fmt.Scan(&word2)
			result := check(word1, word2)
			if result {
				fmt.Println("YES")
			} else {
				fmt.Println("NO")
			}
		case "count":
			fmt.Scan(&word1)
			result := count(word1)
			fmt.Println(result)
		case "done":
			return
		}
	}
}
