package main

import "fmt"

func main() {
    // Declare variables for student details
    var name, division, college string
    var rollno int

    // Get input from user
    fmt.Print("Enter Student Name: ")
    fmt.Scanln(&name)  // Use Scanln to read strings with spaces

    fmt.Print("Enter Roll Number: ")
    fmt.Scan(&rollno
    fmt.Print("Enter Division: ")
    fmt.Scan(&division)

    fmt.Print("Enter College Name: ")
    fmt.Scanln(&college)

    // Print the student details
    fmt.Println("\n--- Student Details ---")
    fmt.Println("Name     :", name)
    fmt.Println("Roll No  :", rollno)
    fmt.Println("Division :", division)
    fmt.Println("College  :", college)
}
