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
	
	//Também é possível fazer da seguinte forma. um pouco mais concisa 
	t := template.Must(template.New("CursoTemplate").Parse("Curso: {{.Nome}} - Duração: {{.Duracao}} horas"))
	err = t.Execute(os.Stdout, curso)
	if err != nil {
		panic(err)
	}
}