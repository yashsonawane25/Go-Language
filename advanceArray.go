package main

import (
	"fmt"
	"reflect"
)

func main() {
	// marks := [3]int{80, 90, 85}
	// fmt.Print(marks, "\n")
	// for i := 0; i < len(marks); i++ {
	// 	fmt.Println(marks[i])
	// }
	// for _, value := range marks {
	// 	fmt.Println(value)
	// }
	x := 10
	y := 3.14
	z := "Go"
	b := true
	fmt.Printf("Type of x: %T\n", x)
	fmt.Printf("Type of y: %T\n", y)
	fmt.Printf("Type of z: %T\n", z)
	fmt.Println(reflect.TypeOf(b))
}
