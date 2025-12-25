// package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// )

//	func main() {
//		reader := bufio.NewReader(os.Stdin)
//		fmt.Print("Enter Your full name: ")
//		name, _ := reader.ReadString('\n')
//		fmt.Println("Hello", name)
//	}
// package main

// import "fmt"

// func main() {
// 	// age := 20
// 	// if age >= 18 {
// 	// 	fmt.Println("you can vote")
// 	// } else {
// 	// 	fmt.Println("you cannot vote")
// 	// }
// 	var num int
// 	fmt.Print("Enter your number: ")
// 	fmt.Scan(&num)
// 	if num == 0 {
// 		fmt.Println("number is zero")
// 	} else if num >= 1 {
// 		fmt.Println("number is positive ")
// 	} else {
// 		fmt.Println("number is negative")
// 	}

// }

package main

import "fmt"

func greet(a int, b int) (int, int) {
	return a + b, a * b
}

func main() {
	// i := 1
	// for i <= 6 {
	// 	fmt.Println(i)
	// 	i++
	// }
	// for i := 1; i <= 5; i++ {
	// 	if i == 3 {
	// 		break
	// 	}
	// 	fmt.Println(i)
	// }
	// var n int
	// fmt.Print("Enter number: ")
	// fmt.Scan(&n)
	// for i := 1; i <= n; i++ {
	// 	fmt.Println(i)
	// }

	values, sum := greet(34, 45)
	fmt.Println(values)
	fmt.Println(sum)
}
