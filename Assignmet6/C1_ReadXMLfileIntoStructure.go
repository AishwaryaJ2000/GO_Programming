package main
import (
    "encoding/xml"
    "fmt"
    "os"
)

type Student struct {
    Name string `xml:"name"`
    Age  int    `xml:"age"`
}

func main() {
    file, _ := os.ReadFile("data.xml")

    var s Student
    xml.Unmarshal(file, &s)

    fmt.Println("Name:", s.Name)
    fmt.Println("Age:", s.Age)
}