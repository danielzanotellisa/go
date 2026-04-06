package main

import "fmt"

type Author struct {
	Name  string
	Books []Book
}

type Book struct {
	Title string
	Author *Author
}

type Writter interface {
	Publish() string
}

type Journalist struct {
	Name string
}

func main() {

	var tolkien Author
	
	tolkien.Name = "Tolkien"
	tolkien.WriteBook()

	lor := Book{
		Title:  "Lord Of The Rings",
		Author: &tolkien,
	}
	
	hobbit := Book{
		Title: "The Hobbit",
		Author: &tolkien,
	}
	
	tolkien.Books = append(tolkien.Books, lor)
	tolkien.Books = append(tolkien.Books, hobbit)
	
	lele := Journalist{
		Name: "Lele",
	}
	fmt.Println(Publish(lele))
	fmt.Println(Publish(tolkien))
	
	
	for _, b := range tolkien.Books {
	fmt.Printf("%s by %s\n", b.Title, b.Author.Name)
	
	
	}
	fmt.Println	(tolkien)
}

func Publish(writter Writter) string {
	return writter.Publish()
}

func (a Author) Publish() string {
	return "I, Tolkien, published a book"
}

func (j Journalist) Publish() string {
	return "Publicando matéria"
}

func (a Author) WriteBook() string{
	return "Writing a book..."
}
