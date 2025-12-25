// package main

// import "fmt"

// func addHundred(x int) int {
// 	return x + 100
// }
// func partialSum(x ...int) func() {
// 	sum := 0
// 	for _, value := range x {
// 		sum += value
// 	}
// 	return func() {
// 		fmt.Println(addHundred(sum))
// 	}
// }
// func main() {
// 	partial := partialSum(1, 2, 3, 4, 5)
// 	partial()
// }

// package main

// func addHundred(x int) int {
// 	return x + 100
// }
// func partialSum(x ...int) func() int {
// 	sum := 0
// 	for _, value := range x {
// 		sum += value
// 	}
// 	return func() int {
// 		return addHundred(sum)
// 	}
// }
// func main() {
// 	partial := partialSum(1, 2, 3)
// 	partial()
// }

// package main

// import "fmt"

// func addHundred(x int) int {
// 	return x + 100
// }
// func partialSum(add100 func(x int) int, x ...int) int {
// 	sum := 0
// 	for _, value := range x {
// 		sum += value
// 	}
// 	return add100(sum)

// }
// func main() {
// 	partial := partialSum(addHundred, 1, 2, 3)
// 	fmt.Println(partial)
// }

// package main

// import "fmt"

// func addHundred(x int) {
// 	fmt.Println(x + 100)
// }
// func partialSum(add100 func(x int), x ...int) int {
// 	sum := 0
// 	for _, value := range x {
// 		sum += value
// 	}
// 	add100(sum)
// 	return 0
// }
// func main() {
// 	partial := partialSum(addHundred, 1, 2, 3)
// 	fmt.Println(partial)
// }

// package main

// import "fmt"

// func printString(str string) {
// 	fmt.Printf("%q ", str)
// }

// func printInt(i int) {
// 	fmt.Printf("%d ", i)
// }

// func printFloat(f float64) {
// 	fmt.Printf("%.2f ", f)
// }
// func main() {
// 	printString("browser")
// 	defer printInt(32)
// 	defer printFloat(0.24)
// 	printString("chrome")
// 	printInt(90)
// 	defer printFloat(89)
// 	printInt(900)
// }

// package main

// import (
// 	"fmt"
// 	"strings"
// )

// func getString(str string) (string, string) {
// 	return strings.ToLower(str), strings.ToUpper(str)
// }

// func main() {
// 	_, lower := getString("BROWSER")
// 	fmt.Println(lower)
// }

package main

import (
	"fmt"
)

func main() {
	fmt.Println(f1())
}

func f1() int {
	return f2()
}

func f2() int {
	return 1
}
