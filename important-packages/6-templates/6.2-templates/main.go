package main

import (
	"html/template"
	"net/http"
	"strings"
)

type Curso struct {
	Nome string
	Duracao int
}

type Cursos []Curso
func ToUpper(s string) string {
	return strings.ToUpper(s)
}
func main() {
	templates := []string{
		"header.html",
		"content.html",
		"footer.html",
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t := template.Must(template.New("content.html").Funcs(template.FuncMap{"ToUpper": ToUpper}).ParseFiles(templates...))
		err := t.Execute(w, Cursos{
			{Nome: "Go", Duracao: 10},
			{Nome: "Python", Duracao: 20},
			{Nome: "Java", Duracao: 30},
			{Nome: "JavaScript", Duracao: 40},
		})
		if err != nil {
			panic(err)
		}
		
	})
	
	http.ListenAndServe(":8282", nil)
}


