package main

import "fmt"

func main() {
	var x, y int = 100, 90
	// z := x | y

	fmt.Println(!(((x + y) >> 2) == 47))
	// t := x ^ y
	// fmt.Println(t)
}
