package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type CEP struct {
	CEP          string `json:"cep"`
	Logradouro   string `json:"logradouro"`
	Complemento  string `json:"complemento"`
	Bairro       string `json:"bairro"`
	Unidade	  	 string `json:"unidade"`
	Localidade   string `json:"localidade"`
	UF           string `json:"uf"`
	Estado 	  	 string `json:"estado"`
	Regiao	  	 string `json:"regiao"`
	IBGE         string `json:"ibge"`
	GIA          string `json:"gia"`
	DDD          string `json:"ddd"`
	Siafi        string `json:"siafi"`
}

func main() {
	for _,url := range os.Args[1:] {
		req, err := http.Get(url)
		
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao fazer a request: %v\n", err)
		}
		
		defer req.Body.Close()
		res, err := io.ReadAll(req.Body)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao ler o corpo da resposta: %v\n", err)
		}
		fmt.Println(string(res))
		
		var endereco CEP
		
		err = json.Unmarshal(res, &endereco)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao desserializar o JSON: %v\n", err)
		}
		
		file, err := os.Create("endereco.txt")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao criar o arquivo: %v\n", err)
		}
		defer file.Close()
		_, err = file.WriteString(fmt.Sprintf("CEP: %s, Logradouro: %s, Bairro: %s, Localidade: %s, UF: %s\n", endereco.CEP, endereco.Logradouro, endereco.Bairro, endereco.Localidade, endereco.UF))
	}

}