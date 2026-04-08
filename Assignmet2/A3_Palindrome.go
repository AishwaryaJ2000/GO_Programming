package main
import "fmt"

func palindrome(n int) bool {
    rev, temp := 0, n
    for temp > 0 {
        rev = rev*10 + temp%10
        temp /= 10
    }
    return rev == n
}

func main() {
    if palindrome(121) {
        fmt.Println("Palindrome")
    } else {
        fmt.Println("Not Palindrome")
    }
}