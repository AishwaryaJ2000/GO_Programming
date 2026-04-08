package main
import "fmt"

func main() {
    var rows int
    fmt.Print("Enter number of rows: ")
    fmt.Scanln(&rows)

    for i := 0; i < rows; i++ {
        num := 1
        for j := 0; j <= i; j++ {
            fmt.Print(num, " ")
            num = num * (i - j) / (j + 1)
        }
        fmt.Println()
    }
}