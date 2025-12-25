package main

import "fmt"

func main() {
	for i := 0; i <= 5; i++ {
		fmt.Println(i * i)
		if i == 3 {
			break
		}
	}
	// sum := 0
	// for {
	// 	sum++
	// }
	// fmt.Println(sum)
	// i := 5
	// j := 0
	// for j > 5 {
	// 	fmt.Println(i * 2)
	// 	j += 1
	// }
}
