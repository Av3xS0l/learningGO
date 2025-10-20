// Patriks Gustavs Rinkevičs 241RDB044
package main

import (
	"fmt"
	"slices"
	"strconv"
)

func main() {
	fmt.Println("First sequence of numbers")
	var mas1 []int = readArray()
	fmt.Println("Second sequence of numbers")
	var mas2 []int = readArray()

	var result []int = compArrays(&mas1, &mas2)

	outputData(&result)
}

func readArray() []int {
	var input string
	var output = []int{}
	for {
		fmt.Print("Input number: ")
		fmt.Scan(&input)
		num, err := strconv.Atoi(input)
		if err == nil {
			if num == 0 {
				break
			}
			output = append(output, num)
		} else {
			fmt.Println("input-output error")
		}
	}
	return output
}

func compArrays(mas1 *[]int, mas2 *[]int) []int {
	var result = []int{}
	for _, num := range *mas1 {
		if !slices.Contains(*mas2, num) {
			result = append(result, num)
		}
	}
	return result
}

func outputData(data *[]int) {
	fmt.Print("Result: ")
	for _, num := range *data {
		fmt.Printf("%v ", num)
	}
}
