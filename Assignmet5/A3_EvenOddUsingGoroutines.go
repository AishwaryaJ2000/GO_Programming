package main
import "fmt"

func even(ch chan int, done chan bool) {
    for val := range ch {
        if val%2 == 0 {
            fmt.Println("Even:", val)
        }
    }
    done <- true
}

func odd(ch chan int, done chan bool) {
    for val := range ch {
        if val%2 != 0 {
            fmt.Println("Odd:", val)
        }
    }
    done <- true
}

func main() {
    arr := []int{1,2,3,4,5,6,7,8}

    evenCh := make(chan int)
    oddCh := make(chan int)
    done := make(chan bool)

    go even(evenCh, done)
    go odd(oddCh, done)

    for _, v := range arr {
        evenCh <- v
        oddCh <- v
    }

    close(evenCh)
    close(oddCh)

    <-done
    <-done
}