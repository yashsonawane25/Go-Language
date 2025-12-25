package main

import (
	"fmt"
	"strconv"
)

func main() {
	// var city string = "kolkata"
	// var name string = "yash"
	// fmt.Printf("He is best %v player %v", city, name)
	// var marks string = "yash"
	// fmt.Printf("makrs is %d", marks)
	// var (
	// 	s string = "yash"
	// 	i int    = 5
	// )
	// fmt.Println(s)
	// fmt.Println(i)

	// city := "kurha"
	// {
	// 	country := "india"
	// 	fmt.Println(country)
	// 	fmt.Println(city)
	// }

	// var i int
	// fmt.Printf("%d", i)
	// var name string
	// fmt.Print("Enter your name: ")
	// fmt.Scanf("%s", &name)
	// fmt.Println("Hey there,", name)

	// var name string
	// var isMuggle bool
	// fmt.Print("Enter your name: ")
	// fmt.Scanf("%s %t", &name, &isMuggle)
	// fmt.Println(name, isMuggle)

	// var a string
	// var b int
	// fmt.Print("Enter a string and number: ")
	// count, err := fmt.Scanf("%s %d", &a, &b)
	// fmt.Println("Count:", count)
	// fmt.Println("error:", err)

	var f string = "200"
	var i int = strconv.Atoi(f)
	fmt.Printf("%v", i)

}
