package main
import "fmt"

type Author struct {
    name  string
    books int
}

func (a Author) show() {
    fmt.Println("Author:", a.name)
    fmt.Println("Books:", a.books)
}

func main() {
    a := Author{"Chetan Bhagat", 10}
    a.show()
}