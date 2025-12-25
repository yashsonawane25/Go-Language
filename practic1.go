package main

import "fmt"

func main() {
	// arr := [5]int{10, 20, 30, 90, 100}
	// new_slice := append(arr[:3], arr[4:]...)
	// fmt.Print(new_slice)
	arr := [10]string{"a", "b", "c"}
	hashmap := make(map[string]int)
	my_slice := arr[:]
	fmt.Println(len(my_slice))
	fmt.Println(cap(my_slice))
	fmt.Println(len(hashmap))
}
