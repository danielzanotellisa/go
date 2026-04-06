package main

import "fmt"

type Player struct {
	nome string
	x_position int
}

func (c *Player) andou() {
	fmt.Printf("O jogador %v andou\n", c.nome)
	c.x_position += 1
	fmt.Printf("Posição atual %v\n",c.x_position)
}

func main() {
	daniel := Player{
		nome: "Daniel",
		x_position: 0,
	}
	
	daniel.andou()
	daniel.andou()
	
}