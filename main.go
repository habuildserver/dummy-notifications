package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/habuildserver/dummy-notifications/handlers"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3002"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handlers.Health)
	mux.HandleFunc("POST /send", handlers.Send)

	fmt.Printf("Notifications service on :%s\n", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
