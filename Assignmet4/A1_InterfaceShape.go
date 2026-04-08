package main
import (
    "fmt"
    "time"
)

func display() {
    fmt.Println("Hello Goroutine")
}

func main() {
    go display()
    time.Sleep(time.Second)
}