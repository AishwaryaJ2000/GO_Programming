package main
import "fmt"

type Book struct {
    id     int
    title  string
    author string
    price  float64
}

func main() {
    var n int
    fmt.Print("Enter number of books: ")
    fmt.Scanln(&n)

    books := make([]Book, n)

    for i := 0; i < n; i++ {
        fmt.Println("Enter details of book", i+1)
        fmt.Scanln(&books[i].id)
        fmt.Scanln(&books[i].title)
        fmt.Scanln(&books[i].author)
        fmt.Scanln(&books[i].price)
    }

    fmt.Println("\nBook Details:")
    for _, b := range books {
        fmt.Println(b.id, b.title, b.author, b.price)
    }
}