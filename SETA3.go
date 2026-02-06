package main

import "fmt"

func main() {
    var a, b int

    // Input numbers
    fmt.Print("Enter first number (a): ")
    fmt.Scan(&a)
    fmt.Print("Enter second number (b): ")
    fmt.Scan(&b)

    fmt.Println("Before swapping: a =", a, "b =", b)

    // Swap without temporary variable
    a = a + b
    b = a - b
    a = a - b

    fmt.Println("After swapping: a =", a, "b =", b)
}
