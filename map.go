package main

import "fmt"

func main() {
	codes := map[string]string{"en": "English", "fr": "French", "es": "Spanish"}
	// fmt.Println(codes["en"])
	// fmt.Println(codes["fr"])
	// fmt.Println(codes["ys"])
	// value, found := codes["yn"]
	// fmt.Println(found, value)
	codes["it"] = "Italian"
	fmt.Println(codes)
	delete(codes, "en")
	fmt.Println(codes)
	for key, value := range codes {
		fmt.Println(key, "=>", value)
	}
}
