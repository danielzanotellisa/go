package main

import (
	"os"
	"text/template"
)

type Curso struct {
	Nome string
	Duracao int
}

func main() {
	curso := Curso{Nome: "Go", Duracao: 10}
	tmp := template.New("CursoTemplate")
	tmp, err := tmp.Parse("Curso: {{.Nome}} - Duração: {{.Duracao}} horas")
	if err != nil {
		panic(err)
	}
	err = tmp.Execute(os.Stdout, curso)
	if err != nil {
		panic(err)
	}
}