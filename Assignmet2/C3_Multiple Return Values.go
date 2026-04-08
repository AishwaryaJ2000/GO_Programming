package main
import "fmt"

func calc(a int) (int, int) {
    return a + 2, a * 2
}

func main() {
    x, y := calc(5)
    fmt.Println(x, y)
}