package main
import "fmt"

type Student struct {
    name string
    age  int
}

func (s *Student) show() {
    fmt.Println("Name:", s.name)
    fmt.Println("Age:", s.age)
}

func main() {
    s := Student{"Rahul", 20}
    s.show()
}