package main

import "fmt"

func main() {
	// var arr [3][2]int = [3][2]int{
	// 	{1, 2},
	// 	{3, 4},
	// 	{5, 6},
	// }
	// fmt.Println(arr[2][1])
	// arr := [5]bool{true, true, true, true}
	// for i := 0; i < len(arr); i++ {
	// 	if arr[i] {
	// 		fmt.Println(i)
	// 	}
	// }

	arr := [5][2]string{{"a"}, {"b"}, {"c"}}
	fmt.Println(arr[0][0])
	fmt.Println(arr[1][1])
	fmt.Println(arr[2][0])

}
