package main

import (
	"log"
	"net/http"

	"github.com/tamer575/assignment2/internal/server"
	"github.com/tamer575/assignment2/internal/store"
)

func main() {
	st := store.NewStore[string, string]()
	srv := server.NewServer(st)
	log.Println("server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", srv.Routes()))
}
