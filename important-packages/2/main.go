package main

import (
	"encoding/json"
	"os"
)

type Conta struct {
	Numero int `json:"numero"` //criação de tags para que possa ser possível criar o bind
	Saldo int `json:"-"` //ignorar o campo, ou seja, não vai ser serializado, nem desserializado
}

func main() {
	//Manipulando JSON
	conta := Conta{Numero: 123, Saldo: 1000}
	
	//Utilizando o marshall, para poder entregar para algum arquivo, webserver etc
	// res,err := json.Marshal(conta)
	
	// if err != nil {
	// 	panic(err)
	// }
	
	// println(string(res))
	
	//Criando um encoder
	err := json.NewEncoder(os.Stdout).Encode(conta)
	if err != nil {
		panic(err)
	}
	
	jsonPuro := []byte(`{"numero":222,"saldo":1000}`)
	var contaX Conta
	err = json.Unmarshal(jsonPuro, &contaX)
	
	if err != nil {
		panic(err)
	}
	
	println(contaX.Numero)
	
}