// Patriks Gustavs Rinkevičs 241RDB044
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {

	var allArgs = os.Args[1:]

	if len(os.Args) == 1 {
		fmt.Print("Input number: ")
		var input string

		fmt.Scan(&input)
		x, err := strconv.Atoi(input)
		if err == nil && x > 1 {
			pirmreizinataji(x)
		} else {
			fmt.Println("input-output error")
			return
		}
	} else {
		for _, val := range allArgs {
			x, err := strconv.Atoi(val)
			if err == nil && x > 1 {
				pirmreizinataji(x)
			}
		}
	}
}

func pirmreizinataji(skaitlis int) {
	fmt.Printf("%v: ", skaitlis)
	for i := 2; i <= skaitlis; i++ {
		for skaitlis%i == 0 && skaitlis > 0 {
			fmt.Printf("%v ", i)
			skaitlis = skaitlis / i
		}
	}
	fmt.Print("\n")
}
