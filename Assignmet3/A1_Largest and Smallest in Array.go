package main
import "fmt"

func main() {
    arr := []int{10, 5, 20, 8, 25}

    max := arr[0]
    min := arr[0]

    for _, v := range arr {
        if v > max {
            max = v
        }
        if v < min {
            min = v
        }
    }

    fmt.Println("Largest:", max)
    fmt.Println("Smallest:", min)
}