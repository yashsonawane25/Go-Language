package main

import "fmt"

func main() {
	arr := [5]int{10, 20, 30, 40, 50}
	slice := arr[:3]
	fmt.Println("Befor modification: ")
	fmt.Println("Array: ", arr)
	fmt.Println(len(arr))
}
