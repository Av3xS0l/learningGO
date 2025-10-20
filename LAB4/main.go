package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
)

func main() {
	// Skaitļu ievade
	var choice int = 0
	for {
		fmt.Print("Keyboard intput | 1\nRandom values | 2\n>")
		fmt.Scan(&choice)
		if choice == 1 || choice == 2 {
			break
		}
	}
	var ievaddati = []int{}
	choice--
	if choice == 0 {
		fmt.Print("Enter numbers: ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		skaitli := strings.Fields(input)

		for _, s := range skaitli {
			num, err := strconv.Atoi(s)
			if err != nil {
				fmt.Print("Invalid input!")
				return
			}
			ievaddati = append(ievaddati, num)
		}
		var garums = len(ievaddati)
		if garums < 10 {
			fmt.Print("Not enough numbers!")
			return
		}
	} else {
		var n int
		fmt.Print("Enter number of elements: ")
		fmt.Scan(&n)
		if n < 10 {
			n = 10
		}
		ievaddati = rand_vals(n)
		fmt.Println(ievaddati)
	}
	var garums = len(ievaddati)
	var N int = int(math.Sqrt(float64(garums)))

	if N < 4 {
		N = 4
	}
	var chunks = [][]int{}
	baseSize := int(garums / N)
	bigChunks := garums % N
	var stop int = 0

	for range bigChunks {
		chunks = append(chunks, ievaddati[stop:(baseSize+1+stop)])
		stop += (baseSize + 1)
	}
	for i := bigChunks; i < N; i++ {
		chunks = append(chunks, ievaddati[stop:(stop+baseSize)])
		stop += baseSize
	}

	var wg sync.WaitGroup
	wg.Add(N)
	// uzsāk gorutīnas
	for i := range N {
		go sort(chunks[i], &wg)
	}
	// sagaida, kad visas ir pabeigtas
	wg.Wait()
	// apvieno rezultātu
	result := []int{}
	result = append(result, chunks[0]...)

	for i := range N - 1 {
		mid := len(result) - 1
		result = append(result, chunks[i+1]...)
		stop := len(result) - 1
		_merge(result, 0, mid, stop)
	}
	fmt.Print(result)
}

func sort(mazais []int, wg *sync.WaitGroup) []int {
	defer wg.Done()
	_sort(mazais, 0, len(mazais)-1)
	return mazais
}

func _sort(arr []int, left, right int) {
	if left < right {
		mid := int((left + right) / 2)
		_sort(arr, left, mid)
		_sort(arr, mid+1, right)
		_merge(arr, left, mid, right)

	}
}

func _merge(arr []int, left, mid, right int) {
	n1 := mid - left + 1
	n2 := right - mid
	L := make([]int, n1)
	copy(L, arr[left:left+n1])
	R := make([]int, n2)
	copy(R, arr[mid+1:mid+1+n2])

	var i, j int
	k := left
	for i < n1 && j < n2 {
		if L[i] <= R[j] {
			arr[k] = L[i]
			i++
		} else {
			arr[k] = R[j]
			j++
		}
		k++
	}
	for i < n1 {
		arr[k] = L[i]
		i++
		k++
	}
	for j < n2 {
		arr[k] = R[j]
		j++
		k++
	}

}

func rand_vals(n int) []int {
	skaitli := make([]int, n)
	for i := range n {
		skaitli[i] = rand.Intn(100)
	}
	return skaitli
}
