package main

import (
	"fmt"
	"strings"
)

// func main() {
// arr := [5]int{10, 20, 90, 70, 60}
// slice := arr[:3]
// fmt.Println(cap(slice))
// slice_2 := make([]int, 5, 20)
// new_slice := append(slice, slice_2...)
// fmt.Println(cap(new_slice))
// arr := [10]int{10, 20}
// slice := arr[2:8]
// fmt.Println(len(slice))
// fmt.Println(cap(slice))
// ascii_codes := make(map[string]int, 10)
// ascii_codes["A"] = 65
// ascii_codes["F"] = 70
// ascii_codes["K"] = 75
// fmt.Println(len(ascii_codes))
// ascii_codes = make(map[string]int)
// ascii_codes["U"] = 85
// fmt.Println(len(ascii_codes))
// arr := [5]string{"one", "two", "three"}
// slice := arr[:3]
// my_map := make(map[int]string)
// for i, el := range slice {
// 	my_map[i+1] = el
// }
// fmt.Println(my_map)
// arr := [5]int{}
// my_map := make(map[string]int)
// my_map["A"] = 65
// my_map["B"] = 66
// i := 0
// for _, value := range my_map {
// 	arr[i] = value
// 	i += 1
// }
// fmt.Println(arr)
// func calcSquare(numbers []int) []int {
//         squares := []int{}
//         for _, v := range numbers {
//                 squares = append(squares, v*v)
//         }
//         return squares

// }

// func main() {
//         nums := [3]int{10, 20, 15}
//         fmt.Println(calcSquare(nums[:]))
// }
// func printStrings(s string, names ...string) {
// 	fmt.Println(s)
// 	for _, value := range names {
// 		fmt.Printf("%s, ", value)
// 	}

// }

// func main() {
// 	printStrings("Hey there", "Joe", "Monica", "Gunther")
// }

func printStrings(names ...string) (names_c []string) {
	names_c := []string{}
	for _, value := range names {
		names_c = append(names_c, strings.ToUpper(value))
	}
	return
}

func main() {
	result := printStrings("Joe", "Monica", "Gunther")
	fmt.Println(result)
}

// }
