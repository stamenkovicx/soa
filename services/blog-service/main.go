package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var client *mongo.Client

func main() {
	// Povezivanje na MongoDB
	clientOptions := options.Client().ApplyURI("mongodb://user:password@blog-db:27017")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	client, err = mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal(err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Connected to MongoDB!")

	// Postavi ruter
	router := mux.NewRouter()

	// Primjeri ruta
	router.HandleFunc("/blogs", getBlogs).Methods("GET")
	router.HandleFunc("/blogs", createBlog).Methods("POST")

	log.Println("Blog service listening on port 8081...")
	log.Fatal(http.ListenAndServe(":8081", router))
}

func getBlogs(w http.ResponseWriter, r *http.Request) {
	// Logika za dobijanje blogova
}

func createBlog(w http.ResponseWriter, r *http.Request) {
	// Logika za kreiranje bloga
}