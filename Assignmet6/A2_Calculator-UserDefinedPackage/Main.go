package main
import (
    "fmt"
    "calculator"
)

func main() {
    var a, b, choice int

    fmt.Print("Enter two numbers: ")
    fmt.Scanln(&a, &b)

    fmt.Println("1.Add 2.Sub")
    fmt.Scanln(&choice)

    if choice == 1 {
        fmt.Println("Result:", calculator.Add(a, b))
    } else {
        fmt.Println("Result:", calculator.Sub(a, b))
    }
}