package main

import "fmt"

func main() {
	var a, b float64
	var choice int

	// Accept numbers
	fmt.Print("Enter first number: ")
	fmt.Scanln(&a)

	fmt.Print("Enter second number: ")
	fmt.Scanln(&b)

	// Menu
	fmt.Println("\nChoose an operation:")
	fmt.Println("1. Addition")
	fmt.Println("2. Subtraction")
	fmt.Println("3. Multiplication")
	fmt.Println("4. Division")

	fmt.Print("Enter your choice: ")
	fmt.Scanln(&choice)

	// Perform operation
	switch choice {
	case 1:
		fmt.Println("Result:", a+b)
	case 2:
		fmt.Println("Result:", a-b)
	case 3:
		fmt.Println("Result:", a*b)
	case 4:
		if b != 0 {
			fmt.Println("Result:", a/b)
		} else {
			fmt.Println("Division by zero is not allowed")
		}
	default:
		fmt.Println("Invalid choice")
	}
}
