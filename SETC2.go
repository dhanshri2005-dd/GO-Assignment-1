package main

import "fmt"

func main() {
	var str1, str2 string

	// Accept input
	fmt.Print("Enter first string: ")
	fmt.Scanln(&str1)

	fmt.Print("Enter second string: ")
	fmt.Scanln(&str2)

	// Compare strings
	if str1 == str2 {
		fmt.Println("Both strings are equal")
	} else {
		fmt.Println("Strings are not equal")
	}
}
