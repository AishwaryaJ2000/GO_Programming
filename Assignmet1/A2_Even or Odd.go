package main
import "fmt"

func main() {
    var num int
    fmt.Print("Enter number: ")
    fmt.Scanln(&num)

    if num%2 == 0 {
        fmt.Println("Even")
    } else {
        fmt.Println("Odd")
    }
}