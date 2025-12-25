package main

import (
	"fmt"
	"strconv"
)

func main() {
	num, err := strconv.Atoi("123")
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	fmt.Println("Number: ", num)
	if err == nil {
		fmt.Println("success")
	}
}
