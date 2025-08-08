package main

import "fmt"

func main() {
	result := Between(2, 5)
	fmt.Println(result)
}

func Between(a int, b int) []int {
	var slice []int
	for i := a; i <= b; i++ {
		slice = append(slice, i)
	}
	return slice
}
