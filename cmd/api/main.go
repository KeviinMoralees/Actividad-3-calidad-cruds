package main

import (
	"log"

	"crud-usuarios/internal/services/rest"
)

func main() {
	handler := rest.NewHandler()
	
	log.Println("Server starting on :8080")
	if err := handler.GetRouter().Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
