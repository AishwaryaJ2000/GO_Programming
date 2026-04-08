package main
import "fmt"

func main() {
    s := []int{1, 2, 3}

    // append
    s = append(s, 4, 5)
    fmt.Println("After append:", s)

    // remove (index 2)
    index := 2
    s = append(s[:index], s[index+1:]...)
    fmt.Println("After remove:", s)

    // copy
    newSlice := make([]int, len(s))
    copy(newSlice, s)
    fmt.Println("Copied slice:", newSlice)
}