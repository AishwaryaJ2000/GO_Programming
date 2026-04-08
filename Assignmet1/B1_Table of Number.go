package main
import "fmt"

func main() {
    var n int
    fmt.Print("Enter number: ")
    fmt.Scanln(&n)

    for i := 1; i <= 10; i++ {
        fmt.Println(n, "x", i, "=", n*i)
    }
}