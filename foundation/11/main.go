package main

func main() {
	a := 10
	println(a)
	var p *int = &a 
	*p = 20
	b := &a
	println(b)
	println(p)
	println(*b)
	*b = 30
	println(*b)
	println(&a)
}