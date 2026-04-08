package main
import (
    "fmt"
    "os"
)

func main() {
    fileInfo, _ := os.Stat("test.txt")

    fmt.Println("Name:", fileInfo.Name())
    fmt.Println("Size:", fileInfo.Size())
    fmt.Println("Mode:", fileInfo.Mode())
    fmt.Println("Modified:", fileInfo.ModTime())
}