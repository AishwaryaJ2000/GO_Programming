package main
import "fmt"

func calc(a int) (x, y int) {
    x = a + 5
    y = a - 5
    return
}

func main() {
    a, b := calc(10)
    fmt.Println(a, b)
}