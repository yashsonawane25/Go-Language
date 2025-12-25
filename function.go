package main

import (
	"fmt"
	"strconv"
)

// func addNumbers(a int, b int) int {
// 	sum := a + b
// 	return sum
// }
// func main() {
// 	result := addNumbers(5, 7)
// 	fmt.Println("The sum is:", result)

// func printDetails(s string) {
// 	fmt.Println(s)
// }

// func main() {
// 	x := printDetails("Joe")
// 	fmt.Print(x)

var (
	cube = func(i int) string {
		c := i * i * i
		return strconv.Itoa(c)
	}
)

func main() {
	x := cube(8)
	fmt.Printf("%T %v", x, x)
}
