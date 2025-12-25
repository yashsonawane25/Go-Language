package main

import "fmt"

func print(n int) {
	// base case
	fmt.Printf("%d ", n*n)
	print(n - 1)
}

func main() {
	print(2)
}
