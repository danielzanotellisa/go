package main

import "fmt"

func main() {
	s := []int{10,20,30,40,50}
	fmt.Printf("len=%d, cap=%d %v\n", len(s), cap(s), s)
	
	s = append(s, 60)
	
	fmt.Printf("len=%d, cap=%d %v\n", len(s), cap(s), s)
}