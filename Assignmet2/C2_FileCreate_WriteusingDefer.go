package main
import (
    "fmt"
    "os"
)

func main() {
    file, _ := os.Create("test.txt")
    defer file.Close()

    file.WriteString("Hello World")
    fmt.Println("File written")
}