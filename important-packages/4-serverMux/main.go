package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

//Cria um novo MUX usando o GORILLA MUX, para fins de lidar com subrotas
//que possuem o mesmo prefixo


func main() {
	r := mux.NewRouter()
	r.HandleFunc("/", homeHandler)
	r.HandleFunc("/all", allHandler).Methods(http.MethodGet)
	subRoutes := r.PathPrefix("/sub").Subrouter()
	subRoutes.HandleFunc("/all", subAllHandler).Methods(http.MethodGet)	
	log.Fatal(http.ListenAndServe(":8090", r))
	 
}


func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hello, World!"))
}

func allHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("All not the sub Handler"))
}

func subAllHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Sub All Handler"))
}