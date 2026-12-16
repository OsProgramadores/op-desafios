package main

import (
	"fmt"
	"os"
	"strconv"
)

func isPalindrome(n uint64) bool {
	str := strconv.FormatUint(n, 10)

	left, right := 0, len(str)-1

	for left < right {
		if str[left] != str[right] {
			return false
		}

		left++
		right--
	}

	return true
}

func findPalindromes(start, end uint64) []uint64 {
	var result []uint64

	for i := start; ; i++ {
		if isPalindrome(i) {
			result = append(result, i)
		}

		if i == end {
			break
		}
	}

	return result
}

func parseNumber(value string) (uint64, error) {
	n, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, err
	}

	if n == 0 {
		return 0, fmt.Errorf("o número deve ser maior que zero")
	}

	return n, nil
}

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Uso: go run main.go <inicio> <fim>")
		os.Exit(1)
	}

	start, err := parseNumber(os.Args[1])
	if err != nil {
		fmt.Println("Erro no início:", err)
		os.Exit(1)
	}

	end, err := parseNumber(os.Args[2])
	if err != nil {
		fmt.Println("Erro no fim:", err)
		os.Exit(1)
	}

	if start > end {
		fmt.Println("Erro: o início não pode ser maior que o fim")
		os.Exit(1)
	}

	fmt.Println(findPalindromes(start, end))
}
