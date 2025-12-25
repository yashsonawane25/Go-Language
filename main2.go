package main

import "fmt"

func main() {
	var name string
	var isMuggle bool
	fmt.Print("Enter your name: ")
	fmt.Scanf("%s %t", &name, &isMuggle)
	fmt.Println(name, isMuggle)
}
