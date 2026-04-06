package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type ViaCEP struct {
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
	
	r := mux.NewRouter()
	
	r.HandleFunc("/{cep}", BuscaCepHandler).Methods(http.MethodGet)
	log.Fatal(http.ListenAndServe(":8080", r))
}

func BuscaCepHandler(w http.ResponseWriter, r *http.Request) {
	cep := mux.Vars(r)["cep"]
	if cep == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`"message": "CEP FALTANDO"`))
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	cepInfo, err := BuscaCEP(cep)
	if err != nil {
		w.Write([]byte(`"message": "CEP NÃO ENCONTRADO"`))
		return
	}
	err = json.NewEncoder(w).Encode(cepInfo)
	if err != nil {
		w.Write([]byte(`"message": "ERRO AO ENCONTRAR O CEP"`))
		return
	}
}

func BuscaCEP(cep string) (*ViaCEP, error) {
	resp, err := http.Get("https://viacep.com.br/ws/" + cep + "/json/")
	if err != nil {
		return nil, err
	}
	
	defer resp.Body.Close()

	res, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	var cepInfo ViaCEP
	
	err = json.Unmarshal(res, &cepInfo)
	if err != nil {
		return nil, err
	}

	return &cepInfo, nil

}