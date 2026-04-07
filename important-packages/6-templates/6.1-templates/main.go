package main

import (
	"html/template"
	"net/http"
)

type Curso struct {
	Nome string
	Duracao int
}

type Cursos []Curso

func main() {
	
	// t := template.Must(template.New("template.html").ParseFiles("template.html"))
	// // err := t.Execute(os.Stdout, Cursos{
	// // 	{Nome: "Go", Duracao: 10},
	// // 	{Nome: "Python", Duracao: 20},
	// // 	{Nome: "Java", Duracao: 30},
	// // 	{Nome: "JavaScript", Duracao: 40},
	// // })
	
	// if err != nil {
	// 	panic(err)
	// }
	
	//Adicionando também a resposta a um webserver
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t := template.Must(template.New("template.html").ParseFiles("template.html"))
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