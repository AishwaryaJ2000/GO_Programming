package main
import (
    "fmt"
    "os"
)

func main() {
    file, _ := os.OpenFile("test.txt", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
    defer file.Close()

    file.WriteString("Appended text\n")

    fmt.Println("Content appended")
}