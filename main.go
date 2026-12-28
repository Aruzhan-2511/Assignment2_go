package main

import (
	"log"
	"net/http"

	"github.com/Aruzhan-2511/Assignment2_go/internal/server"
)

func main() {
	s := server.NewServer()

	log.Println("Server started on http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", s.Routes()))
}
