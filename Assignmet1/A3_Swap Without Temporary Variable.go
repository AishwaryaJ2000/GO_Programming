package main
import "fmt"

func main() {
    a := 10
    b := 20

    a = a + b
    b = a - b
    a = a - b

    fmt.Println("After swap:")
    fmt.Println("a =", a, "b =", b)
}