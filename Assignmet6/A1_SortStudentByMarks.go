package main
import (
    "fmt"
    "sort"
)

type Student struct {
    name  string
    marks int
}

func main() {
    students := []Student{
        {"Rahul", 85},
        {"Amit", 70},
        {"Neha", 90},
    }

    sort.Slice(students, func(i, j int) bool {
        return students[i].marks < students[j].marks
    })

    fmt.Println("Sorted Students:")
    for _, s := range students {
        fmt.Println(s.name, s.marks)
    }
}