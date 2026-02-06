package main

import "fmt"

func main() {
	// Declare strings
	str1 := "Hello "
	str2 := "World"

	// Declare pointers to strings
	p1 := &str1
	p2 := &str2

	// Concatenate using pointers
	result := *p1 + *p2

	// Print result
	fmt.Println("Concatenated String:", result)
}
