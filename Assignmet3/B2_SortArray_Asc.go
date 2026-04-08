package main
import "fmt"

func main() {
    arr := []int{5, 2, 9, 1, 3}

    for i := 0; i < len(arr); i++ {
        for j := i + 1; j < len(arr); j++ {
            if arr[i] > arr[j] {
                arr[i], arr[j] = arr[j], arr[i]
            }
        }
    }

    fmt.Println("Sorted array:", arr)
}
