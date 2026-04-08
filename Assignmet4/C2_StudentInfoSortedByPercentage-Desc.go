package main
import "fmt"

type Shape interface {
    area() int
}

type Square struct {
    side int
}

func (s Square) area() int {
    return s.side * s.side
}

func main() {
    var sh Shape
    sh = Square{5}
    fmt.Println(sh.area())
}