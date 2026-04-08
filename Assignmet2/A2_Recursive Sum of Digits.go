package main
import "fmt"

func sum(n int) int {
    if n == 0 {
        return 0
    }
    return n%10 + sum(n/10)
}

func main() {
    fmt.Println("Sum of digits:", sum(123))
}