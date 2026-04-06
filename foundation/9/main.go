package main

import "fmt"

func main() {
	fmt.Println(sum(3+5+5))
	fmt.Println(sum(3+5+5+10))
	fmt.Println(sum(3+5+5+100+234))
}

func sum(numbers ...int) int {
	total := 0
	
	for _, number := range numbers {
		total += number
	}
	
	return total
}