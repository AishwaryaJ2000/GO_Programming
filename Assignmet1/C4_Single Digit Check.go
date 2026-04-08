package main
import "fmt"

func main() {
    var num int
    fmt.Print("Enter number: ")
    fmt.Scanln(&num)

    if num >= -9 && num <= 9 {
        fmt.Println("Single digit number")
    } else {
        fmt.Println("Not a single digit")
    }
}