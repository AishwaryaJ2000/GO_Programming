package main
import "fmt"

func main() {
    var i interface{} = 100

    value := i.(int)
    fmt.Println("Value:", value)
}