package main
import "fmt"

func main() {
    var a, b [2][2]int
    var result [2][2]int

    fmt.Println("Enter first matrix:")
    for i := 0; i < 2; i++ {
        for j := 0; j < 2; j++ {
            fmt.Scan(&a[i][j])
        }
    }

    fmt.Println("Enter second matrix:")
    for i := 0; i < 2; i++ {
        for j := 0; j < 2; j++ {
            fmt.Scan(&b[i][j])
        }
    }

    for i := 0; i < 2; i++ {
        for j := 0; j < 2; j++ {
            result[i][j] = 0
            for k := 0; k < 2; k++ {
                result[i][j] += a[i][k] * b[k][j]
            }
        }
    }

    fmt.Println("Result:")
    for i := 0; i < 2; i++ {
        fmt.Println(result[i])
    }
}