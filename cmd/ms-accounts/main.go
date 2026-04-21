package main

import (
	"log"
	"net/http"
	"os"

	"github.com/fictional-acme-company/ms-accounts/internal/accountservice"
	"github.com/fictional-acme-company/ms-accounts/internal/httpapi"
)

func main() {
	service := accountservice.NewInMemoryService()
	handler := httpapi.NewHandler(service)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:    ":" + port,
		Handler: handler,
	}

	log.Printf("ms-accounts listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
