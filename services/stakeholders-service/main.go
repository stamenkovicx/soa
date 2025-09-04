package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	// Postavi ruter
	router := mux.NewRouter()

	// Primjeri ruta
	router.HandleFunc("/users", getUsers).Methods("GET")
	router.HandleFunc("/register", registerUser).Methods("POST")

	log.Println("Stakeholders service listening on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", router))
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	// Logika za dobijanje korisnika
}

func registerUser(w http.ResponseWriter, r *http.Request) {
	// Logika za registraciju korisnika
}