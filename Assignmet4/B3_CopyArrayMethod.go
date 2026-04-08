package main
import "fmt"

type Array struct {
    arr [5]int
}

func (a Array) copy() [5]int {
    var b [5]int
    for i := 0; i < len(a.arr); i++ {
        b[i] = a.arr[i]
    }
    return b
}

func main() {
    a := Array{[5]int{1, 2, 3, 4, 5}}
    b := a.copy()

    fmt.Println("Original:", a.arr)
    fmt.Println("Copied:", b)
}