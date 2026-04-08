package main
import "fmt"

func squares(n int, ch chan int) {
    sum := 0
    for n > 0 {
        digit := n % 10
        sum += digit * digit
        n /= 10
    }
    ch <- sum
}

func cubes(n int, ch chan int) {
    sum := 0
    for n > 0 {
        digit := n % 10
        sum += digit * digit * digit
        n /= 10
    }
    ch <- sum
}

func main() {
    num := 123

    ch1 := make(chan int)
    ch2 := make(chan int)

    go squares(num, ch1)
    go cubes(num, ch2)

    sq := <-ch1
    cu := <-ch2

    fmt.Println("Sum of squares =", sq)
    fmt.Println("Sum of cubes =", cu)
    fmt.Println("Final sum =", sq+cu)
}