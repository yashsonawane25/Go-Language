package main

import "fmt"

func main() {
	// var grades [3]int
	// fmt.Println(grades)
	// var fruits [5]int
	// fmt.Println(fruits)
	// var fruits [2]string = [2]string{"apple", "mango"}
	// fmt.Println(fruits)
	// marks := [6]string{"aud", "asgf", "adu"}
	// fmt.Println(len(marks))
	// fmt.Println(marks[2])
	// names := [...]string{"alice", "bob", "charlie"}
	// fmt.Println(len(names))
	var grades [5]int = [5]int{90, 80, 70, 80, 67}
	// for i := 0; i < len(grades); i++ {
	// 	fmt.Println(grades[i])
	// }
	for index, element := range grades {
		fmt.Println(index, "=>", element)
	}
}
