package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	fileServer := http.FileServer(http.Dir("./public"))
	r := mux.NewRouter()
	r.Handle("/", fileServer)
	r.HandleFunc("/blog", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Blog vai aqui"))
	})
	log.Fatal(http.ListenAndServe(":8080", r))
}
