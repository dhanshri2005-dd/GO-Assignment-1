package main

import "fmt"

func main() {
	p := new(int) // allocates memory for int

	*p = 50

	fmt.Println("Value:", *p)
	fmt.Println("Address:", p)
}
