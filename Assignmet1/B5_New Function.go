package main
import "fmt"

func main() {
    ptr := new(int)
    *ptr = 50

    fmt.Println("Value:", *ptr)
}