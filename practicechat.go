package main

import "fmt"

func main() {
	var age int
	var city string

	fmt.Print("Enter age and city: ")
	fmt.Scan(&age, &city)

	fmt.Println("Age of the person is", age)
	fmt.Println("City of the person is", city)
}
