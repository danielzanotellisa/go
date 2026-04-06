package main

import "fmt"

func main() {
	var array [3]int
	array[0] = 10
	array[1] = 20
	array[2] = 30
	
	for i, v := range array {
		fmt.Printf("Valor do array[%d] é: %d\n", i,v)
	}
}