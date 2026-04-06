package main

import "fmt"

func main() {
	fmt.Println(sum(-3,2))
}

func sum(a int,b int) (int, bool) {
	return a + b, a + b > 0
}