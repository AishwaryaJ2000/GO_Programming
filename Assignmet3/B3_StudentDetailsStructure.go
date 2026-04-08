package main
import "fmt"

type Student struct {
    roll  int
    name  string
    m1, m2, m3 int
    total int
    avg   float64
}

func main() {
    var n int
    fmt.Print("Enter number of students: ")
    fmt.Scanln(&n)

    s := make([]Student, n)

    for i := 0; i < n; i++ {
        fmt.Println("Enter details:")
        fmt.Scanln(&s[i].roll, &s[i].name, &s[i].m1, &s[i].m2, &s[i].m3)

        s[i].total = s[i].m1 + s[i].m2 + s[i].m3
        s[i].avg = float64(s[i].total) / 3
    }

    fmt.Println("\nStudent Details:")
    for _, v := range s {
        fmt.Println(v.roll, v.name, v.total, v.avg)
    }
}