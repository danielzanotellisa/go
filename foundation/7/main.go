package main

import "fmt"

func main() {
	salarios := make(map[string]int)
	salarios["daniel"] = 8000
	salarios["pedrao"] = 8000
	
	for name,sal := range salarios {
		fmt.Printf("Nome: %s, Salário: %d\n",name,sal)
	}
	
}