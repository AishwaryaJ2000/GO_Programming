package main
import "fmt"

type Employee struct {
    eno   int
    name  string
    salary float64
}

func main() {
    var n int
    fmt.Print("Enter number of employees: ")
    fmt.Scanln(&n)

    emp := make([]Employee, n)

    for i := 0; i < n; i++ {
        fmt.Scanln(&emp[i].eno, &emp[i].name, &emp[i].salary)
    }

    max := emp[0]

    for _, e := range emp {
        if e.salary > max.salary {
            max = e
        }
    }

    fmt.Println("Employee with highest salary:")
    fmt.Println(max.eno, max.name, max.salary)
}