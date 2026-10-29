package main

import (
	"log"
	"net/http"
	"os"

	"heldnav-risk-engine/internal/httpapi"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Heldnav risk service listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, httpapi.NewServer()))
}
