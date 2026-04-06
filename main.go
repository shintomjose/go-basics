package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	store := NewStore()
	mux := http.NewServeMux()

	// API routes
	registerRoutes(mux, store)

	// Static file server for frontend
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/", fs)

	fmt.Println("Server starting on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
