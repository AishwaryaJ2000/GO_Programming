package main
import (
    "fmt"
    "math/rand"
    "time"
)

func printNumbers(id int) {
    for i := 0; i <= 10; i++ {
        fmt.Println("Goroutine", id, ":", i)
        time.Sleep(time.Millisecond * time.Duration(rand.Intn(250)))
    }
}

func main() {
    rand.Seed(time.Now().UnixNano())

    for i := 1; i <= 5; i++ {
        go printNumbers(i)
    }

    time.Sleep(3 * time.Second)
}