package main
import "fmt"

func check(i interface{}) {
    switch v := i.(type) {
    case int:
        fmt.Println("Integer:", v)
    case string:
        fmt.Println("String:", v)
    case float64:
        fmt.Println("Float:", v)
    default:
        fmt.Println("Unknown type")
    }
}

func main() {
    check(10)
    check("Hello")
    check(3.14)
}