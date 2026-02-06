package main

import "fmt"

func main() {
	var num int

	// Accept number
	fmt.Print("Enter a number: ")
	fmt.Scanln(&num)

	// Check single digit
	if num >= -9 && num <= 9 {
		fmt.Println("The number is a single digit")
	} else {
		fmt.Println("The number is not a single digit")
	}
}
